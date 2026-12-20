"""Acesso às caixas por IMAP e POP3 (biblioteca padrão)."""

from __future__ import annotations

import email
import imaplib
import poplib
from collections.abc import Iterator
from contextlib import contextmanager
from email.policy import default as default_policy

from .config import Config, Mailbox
from .dsn import HEADER_ID


@contextmanager
def imap(cfg: Config, box: Mailbox) -> Iterator[imaplib.IMAP4]:
    cls = imaplib.IMAP4_SSL if cfg.mail_tls else imaplib.IMAP4
    conn = cls(cfg.mail_host, cfg.imap_port, timeout=cfg.mail_timeout)
    try:
        conn.login(box.user, box.password)
        conn.select("INBOX")
        yield conn
    finally:
        try:
            conn.logout()
        except (imaplib.IMAP4.error, OSError):
            pass


def imap_contains(cfg: Config, box: Mailbox, carteiro_id: str) -> bool:
    """Procura a mensagem pelo cabeçalho de rastreio, sem marcá-la como lida."""
    with imap(cfg, box) as conn:
        status, data = conn.search(None, "HEADER", HEADER_ID, carteiro_id)
        return status == "OK" and bool(data and data[0].split())


def imap_unseen(cfg: Config, box: Mailbox) -> list[tuple[bytes, bytes]]:
    """Mensagens não lidas como (uid, bytes), sem alterar flags (BODY.PEEK)."""
    out = []
    with imap(cfg, box) as conn:
        status, data = conn.uid("SEARCH", None, "UNSEEN")
        if status != "OK" or not data or not data[0]:
            return out
        for uid in data[0].split():
            status, parts = conn.uid("FETCH", uid, "(BODY.PEEK[])")
            if status == "OK":
                raw = next((p[1] for p in parts if isinstance(p, tuple)), None)
                if raw:
                    out.append((uid, raw))
    return out


def imap_mark_seen(cfg: Config, box: Mailbox, uids: list[bytes]) -> None:
    if not uids:
        return
    with imap(cfg, box) as conn:
        conn.uid("STORE", b",".join(uids), "+FLAGS", r"(\Seen)")


def pop3_take(cfg: Config, box: Mailbox, carteiro_id: str) -> bool:
    """Acha a mensagem por POP3 (TOP só com cabeçalhos) e a apaga: limpa a caixa da sonda."""
    cls = poplib.POP3_SSL if cfg.mail_tls else poplib.POP3
    conn = cls(cfg.mail_host, cfg.pop3_port, timeout=cfg.mail_timeout)
    found = False
    try:
        conn.user(box.user)
        conn.pass_(box.password)
        _, listing, _ = conn.list()
        for entry in listing:
            number = int(entry.split()[0])
            _, lines, _ = conn.top(number, 0)
            headers = email.message_from_bytes(b"\r\n".join(lines), policy=default_policy)
            if str(headers.get(HEADER_ID, "")).strip() == carteiro_id:
                conn.dele(number)
                found = True
                break
    finally:
        # QUIT efetiva o DELE (estado UPDATE do POP3)
        conn.quit()
    return found
