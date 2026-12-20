"""Gera um DSN como o de um servidor remoto e o entrega por SMTP na caixa de bounces.

O servidor de e-mail local (GreenMail) aceita qualquer destinatário e nunca devolve bounces; este
comando faz o papel do MTA remoto nos experimentos e no teste de ponta a ponta.
"""

from __future__ import annotations

import smtplib
import uuid
from email.message import EmailMessage, Message
from email.utils import formatdate

from .config import Config


def build(
    message_id: str,
    recipient: str,
    bounce_to: str,
    status: str = "5.1.1",
    diagnostic: str = "550 5.1.1 The email account that you tried to reach does not exist",
) -> EmailMessage:
    report = EmailMessage()
    report["From"] = "Mail Delivery System <mailer-daemon@mx.exemplo.test>"
    report["To"] = bounce_to
    report["Subject"] = "Undelivered Mail Returned to Sender"
    report["Date"] = formatdate(localtime=False)
    report["Message-ID"] = f"<{uuid.uuid4()}@mx.exemplo.test>"
    report.set_content("Não foi possível entregar a mensagem ao destinatário abaixo.\n")
    report.make_mixed()
    report.set_type("multipart/report")
    report.set_param("report-type", "delivery-status")

    # message/delivery-status é uma sequência de blocos de cabeçalhos: um da mensagem e um por destinatário
    per_message = Message()
    per_message["Reporting-MTA"] = "dns; mx.exemplo.test"
    per_recipient = Message()
    per_recipient["Final-Recipient"] = f"rfc822; {recipient}"
    per_recipient["Action"] = "failed"
    per_recipient["Status"] = status
    per_recipient["Diagnostic-Code"] = f"smtp; {diagnostic}"
    status_part = Message()
    status_part["Content-Type"] = "message/delivery-status"
    status_part.set_payload([per_message, per_recipient])
    report.attach(status_part)

    headers = EmailMessage()
    headers["Content-Type"] = "text/rfc822-headers"
    headers.set_payload(f"To: {recipient}\nSubject: original\nX-Carteiro-Id: {message_id}\n")
    report.attach(headers)
    return report


def send(cfg: Config, message_id: str, recipient: str, status: str = "5.1.1") -> None:
    msg = build(message_id, recipient, cfg.bounce_mailbox.user, status)
    with smtplib.SMTP(cfg.mail_host, cfg.smtp_port, timeout=cfg.mail_timeout) as smtp:
        # DSNs reais usam remetente nulo (MAIL FROM:<>), mas o GreenMail o recusa
        smtp.send_message(msg, from_addr="mailer-daemon@mx.exemplo.test", to_addrs=[cfg.bounce_mailbox.user])
