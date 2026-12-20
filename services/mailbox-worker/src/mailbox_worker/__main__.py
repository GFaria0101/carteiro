"""Ponto de entrada: `python -m mailbox_worker [run|probe-once|fake-bounce]`."""

from __future__ import annotations

import argparse
import logging
import signal
import sys
import threading
from collections.abc import Callable

from prometheus_client import start_http_server

from . import bounces, fake_bounce, logs, mailboxes
from .api import ApiClient
from .config import Config
from .probe import Probe

log = logging.getLogger("mailbox-worker")


def build_probe(cfg: Config) -> Probe:
    return Probe(
        ApiClient(cfg.api_url, cfg.api_key),
        cfg.probe_mailbox.user,
        imap_contains=lambda mid: mailboxes.imap_contains(cfg, cfg.probe_mailbox, mid),
        pop3_take=lambda mid: mailboxes.pop3_take(cfg, cfg.probe_mailbox, mid),
        timeout=cfg.probe_timeout,
    )


def build_bounce_processor(cfg: Config) -> bounces.BounceProcessor:
    return bounces.BounceProcessor(
        fetch_unseen=lambda: mailboxes.imap_unseen(cfg, cfg.bounce_mailbox),
        mark_seen=lambda uids: mailboxes.imap_mark_seen(cfg, cfg.bounce_mailbox, uids),
        publish=bounces.kafka_publisher(cfg.kafka_config(), cfg.topic_bounce),
    )


def loop(name: str, interval: float, stop: threading.Event, task: Callable[[], object]) -> None:
    while not stop.is_set():
        try:
            task()
        except Exception:  # noqa: BLE001 - uma falha não pode derrubar o laço; a métrica e o log registram
            log.exception("falha no laço %s", name)
            if name == "bounces":
                from .metrics import BOUNCE_ERRORS

                BOUNCE_ERRORS.inc()
        stop.wait(interval)


def run(cfg: Config) -> int:
    start_http_server(cfg.metrics_port)
    stop = threading.Event()
    signal.signal(signal.SIGTERM, lambda *_: stop.set())
    signal.signal(signal.SIGINT, lambda *_: stop.set())

    probe, processor = build_probe(cfg), build_bounce_processor(cfg)
    threads = [
        threading.Thread(target=loop, args=("probe", cfg.probe_interval, stop, probe.run_once), daemon=True),
        threading.Thread(target=loop, args=("bounces", cfg.bounce_interval, stop, processor.run_once), daemon=True),
    ]
    for t in threads:
        t.start()
    log.info("mailbox-worker iniciado", extra={"metrics.port": cfg.metrics_port, "api.url": cfg.api_url})
    stop.wait()
    log.info("encerrando")
    for t in threads:
        t.join(timeout=cfg.mail_timeout + 5)
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="mailbox_worker")
    sub = parser.add_subparsers(dest="command")
    sub.add_parser("run", help="sonda e leitura de bounces em laço, com métricas (padrão)")
    sub.add_parser("probe-once", help="executa a sonda uma vez; código de saída 0 = sucesso")
    fb = sub.add_parser("fake-bounce", help="entrega um DSN de falha na caixa de bounces")
    fb.add_argument("--message-id", required=True)
    fb.add_argument("--recipient", required=True)
    fb.add_argument("--status", default="5.1.1")
    args = parser.parse_args(argv)

    cfg = Config()
    logs.setup(cfg.version)
    if args.command == "probe-once":
        result = build_probe(cfg).run_once()
        print(f"{result.stage} message={result.message_id} latency={result.latency} {result.detail}")
        return 0 if result.success else 1
    if args.command == "fake-bounce":
        fake_bounce.send(cfg, args.message_id, args.recipient, args.status)
        return 0
    return run(cfg)


if __name__ == "__main__":
    sys.exit(main())
