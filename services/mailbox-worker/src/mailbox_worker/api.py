"""Cliente mínimo da API do Carteiro (urllib, sem dependências)."""

from __future__ import annotations

import json
import urllib.error
import urllib.request
from typing import Any


class ApiClient:
    def __init__(self, base_url: str, api_key: str, timeout: float = 10) -> None:
        self.base_url = base_url.rstrip("/")
        self.api_key = api_key
        self.timeout = timeout

    def _call(
        self, method: str, path: str, body: dict[str, Any] | None = None, headers: dict[str, str] | None = None
    ) -> tuple[int, dict[str, Any]]:
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(self.base_url + path, data=data, method=method)  # noqa: S310
        req.add_header("X-Api-Key", self.api_key)
        req.add_header("Accept", "application/json")
        if data is not None:
            req.add_header("Content-Type", "application/json")
        for k, v in (headers or {}).items():
            req.add_header(k, v)
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as resp:  # noqa: S310
                return resp.status, json.loads(resp.read() or b"{}")
        except urllib.error.HTTPError as e:
            payload = e.read()
            try:
                return e.code, json.loads(payload or b"{}")
            except json.JSONDecodeError:
                return e.code, {"raw": payload.decode(errors="replace")}

    def send(self, idempotency_key: str, to: str, subject: str, text: str) -> tuple[int, dict[str, Any]]:
        return self._call(
            "POST", "/v1/messages", {"to": to, "subject": subject, "text": text}, {"Idempotency-Key": idempotency_key}
        )

    def get(self, message_id: str) -> tuple[int, dict[str, Any]]:
        return self._call("GET", f"/v1/messages/{message_id}")
