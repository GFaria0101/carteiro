"""Leitura de notificações de falha de entrega (DSN, RFC 3464)."""

from __future__ import annotations

import email
import uuid
from dataclasses import dataclass
from email.message import Message
from email.policy import default as default_policy

HEADER_ID = "X-Carteiro-Id"
# Namespace fixo: o mesmo DSN lido duas vezes gera o mesmo eventId e a API deduplica
_NAMESPACE = uuid.UUID("5b0c8f4e-4f7c-4d36-9d0a-6a9b8c2f1e01")


@dataclass(frozen=True)
class Bounce:
    event_id: str
    message_id: str | None
    recipient: str
    status: str
    diagnostic: str

    @property
    def permanent(self) -> bool:
        return self.status.startswith("5")


def parse(raw: bytes) -> list[Bounce]:
    """Devolve um Bounce por destinatário com Action: failed. Lista vazia = não é um DSN de falha."""
    msg = email.message_from_bytes(raw, policy=default_policy)
    if msg.get_content_type() != "multipart/report" or msg.get_param("report-type") != "delivery-status":
        return []

    status_part = next((p for p in msg.walk() if p.get_content_type() == "message/delivery-status"), None)
    if status_part is None:
        return []

    original_id = _original_message_id(msg)
    dsn_id = str(msg.get("Message-ID", "")).strip()
    bounces = []
    # O primeiro bloco traz campos da mensagem; os seguintes, um por destinatário
    for block in _blocks(status_part)[1:]:
        if str(block.get("Action", "")).strip().lower() != "failed":
            continue
        recipient = _address(block.get("Final-Recipient") or block.get("Original-Recipient") or "")
        if not recipient:
            continue
        status = str(block.get("Status", "5.0.0")).strip()
        diagnostic = _strip_type(str(block.get("Diagnostic-Code", "")))
        event_id = str(uuid.uuid5(_NAMESPACE, f"{dsn_id}|{recipient}|{original_id}"))
        bounces.append(Bounce(event_id, original_id, recipient, status, diagnostic[:400]))
    return bounces


def _blocks(part: Message) -> list[Message]:
    payload = part.get_payload()
    if isinstance(payload, list):
        return payload
    # Alguns MTAs mandam o delivery-status como texto puro: separa os blocos por linha em branco
    text = payload if isinstance(payload, str) else part.get_content()
    return [email.message_from_string(b.strip() + "\n") for b in text.split("\n\n") if b.strip()]


def _original_message_id(msg: Message) -> str | None:
    for part in msg.walk():
        ctype = part.get_content_type()
        if ctype == "message/rfc822":
            inner = part.get_payload()
            inner = inner[0] if isinstance(inner, list) else inner
            if isinstance(inner, Message) and inner.get(HEADER_ID):
                return str(inner[HEADER_ID]).strip()
        elif ctype == "text/rfc822-headers":
            headers = email.message_from_string(part.get_content())
            if headers.get(HEADER_ID):
                return str(headers[HEADER_ID]).strip()
    return None


def _strip_type(value: str) -> str:
    """'rfc822; ana@x' -> 'ana@x'; 'smtp; 550 ...' -> '550 ...'"""
    return value.split(";", 1)[1].strip() if ";" in value else value.strip()


def _address(value: object) -> str:
    return _strip_type(str(value)).strip("<>").lower()
