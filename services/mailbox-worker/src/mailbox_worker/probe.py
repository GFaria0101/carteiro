"""Sonda sintética: envia pela API, confirma por IMAP e POP3 e confere o estado na API."""

from __future__ import annotations

import logging
import time
import uuid
from collections.abc import Callable
from dataclasses import dataclass

from . import metrics
from .api import ApiClient

log = logging.getLogger("probe")


@dataclass
class ProbeResult:
    success: bool
    stage: str  # etapa que falhou, ou "done"
    message_id: str | None = None
    latency: float | None = None
    detail: str = ""


class Probe:
    def __init__(
        self,
        api: ApiClient,
        mailbox_address: str,
        imap_contains: Callable[[str], bool],
        pop3_take: Callable[[str], bool],
        timeout: float = 60,
        poll: float = 0.5,
        clock: Callable[[], float] = time.monotonic,
        sleep: Callable[[float], None] = time.sleep,
    ) -> None:
        self.api = api
        self.mailbox_address = mailbox_address
        self.imap_contains = imap_contains
        self.pop3_take = pop3_take
        self.timeout = timeout
        self.poll = poll
        self.clock = clock
        self.sleep = sleep

    def run_once(self) -> ProbeResult:
        result = self._run()
        metrics.PROBE_RUNS.labels("success" if result.success else "failure").inc()
        if result.success:
            metrics.PROBE_LAST_SUCCESS.set_to_current_time()
            metrics.PROBE_E2E.observe(result.latency or 0)
            log.info("sonda ok", extra={"carteiro.message_id": result.message_id, "probe.latency_s": result.latency})
        else:
            metrics.PROBE_FAILURES.labels(result.stage).inc()
            log.warning(
                "sonda falhou",
                extra={
                    "probe.stage": result.stage,
                    "carteiro.message_id": result.message_id,
                    "error.message": result.detail,
                },
            )
        return result

    def _wait(self, check: Callable[[], bool]) -> bool:
        deadline = self.clock() + self.timeout
        while self.clock() < deadline:
            try:
                if check():
                    return True
            except OSError as e:  # rede ou protocolo: tenta de novo até o prazo
                log.debug("verificação falhou: %s", e)
            self.sleep(self.poll)
        return False

    def _run(self) -> ProbeResult:
        run_id = uuid.uuid4().hex
        start = self.clock()
        try:
            status, body = self.api.send(
                f"probe-{run_id}", self.mailbox_address, f"carteiro-probe {run_id}", "Mensagem da sonda sintética."
            )
        except OSError as e:
            metrics.PROTOCOL_UP.labels("api").set(0)
            return ProbeResult(False, "api", detail=str(e))
        if status != 202:
            metrics.PROTOCOL_UP.labels("api").set(0)
            return ProbeResult(False, "api", detail=f"HTTP {status}: {body}")
        metrics.PROTOCOL_UP.labels("api").set(1)
        message_id = body["id"]

        # A mensagem só chega na caixa se o dispatcher conseguiu falar SMTP com o servidor
        if not self._wait(lambda: self.imap_contains(message_id)):
            metrics.PROTOCOL_UP.labels("imap").set(0)
            return ProbeResult(False, "imap", message_id, detail="mensagem não apareceu via IMAP no prazo")
        latency = self.clock() - start
        metrics.PROTOCOL_UP.labels("smtp").set(1)
        metrics.PROTOCOL_UP.labels("imap").set(1)

        try:
            taken = self.pop3_take(message_id)
        except (OSError, EOFError) as e:
            taken, error = False, str(e)
        else:
            error = "mensagem não encontrada via POP3"
        if not taken:
            metrics.PROTOCOL_UP.labels("pop3").set(0)
            return ProbeResult(False, "pop3", message_id, latency, error)
        metrics.PROTOCOL_UP.labels("pop3").set(1)

        if not self._wait(lambda: self.api.get(message_id)[1].get("status") == "SENT"):
            return ProbeResult(False, "status", message_id, latency, "API não mostrou SENT no prazo")
        return ProbeResult(True, "done", message_id, latency)
