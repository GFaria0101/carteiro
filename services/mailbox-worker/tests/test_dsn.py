from mailbox_worker import dsn, fake_bounce

MESSAGE_ID = "0b76a801-50d0-4cad-ab27-bf9f823cf1d1"


def test_parses_generated_dsn():
    raw = fake_bounce.build(MESSAGE_ID, "Ana@Exemplo.test", "bounces@carteiro.local").as_bytes()

    [bounce] = dsn.parse(raw)

    assert bounce.message_id == MESSAGE_ID
    assert bounce.recipient == "ana@exemplo.test"
    assert bounce.status == "5.1.1"
    assert bounce.permanent
    assert bounce.diagnostic.startswith("550 5.1.1")


def test_same_dsn_produces_same_event_id():
    raw = fake_bounce.build(MESSAGE_ID, "ana@exemplo.test", "bounces@carteiro.local").as_bytes()

    assert dsn.parse(raw)[0].event_id == dsn.parse(raw)[0].event_id


def test_soft_bounce_is_not_permanent():
    raw = fake_bounce.build(MESSAGE_ID, "ana@exemplo.test", "b@x", status="4.2.2").as_bytes()

    assert not dsn.parse(raw)[0].permanent


# DSN no formato do Postfix: original anexado como message/rfc822
POSTFIX_DSN = b"""From: MAILER-DAEMON@mx.exemplo.test (Mail Delivery System)
To: bounces@carteiro.local
Subject: Undelivered Mail Returned to Sender
Message-Id: <20261220101500.ABCDEF@mx.exemplo.test>
MIME-Version: 1.0
Content-Type: multipart/report; report-type=delivery-status; boundary="B1"

--B1
Content-Type: text/plain

I'm sorry to have to inform you that your message could not be delivered.

--B1
Content-Type: message/delivery-status

Reporting-MTA: dns; mx.exemplo.test
Arrival-Date: Sun, 20 Dec 2026 10:15:00 +0000

Final-Recipient: rfc822; bia@exemplo.test
Original-Recipient: rfc822;bia@exemplo.test
Action: failed
Status: 5.2.1
Diagnostic-Code: smtp; 550 5.2.1 mailbox disabled

Final-Recipient: rfc822; caio@exemplo.test
Action: delayed
Status: 4.4.1

--B1
Content-Type: message/rfc822

From: Carteiro <nao-responda@carteiro.local>
To: bia@exemplo.test
Subject: Pedido
X-Carteiro-Id: 11111111-2222-3333-4444-555555555555

corpo
--B1--
"""


def test_parses_postfix_style_dsn_and_skips_delayed_recipients():
    bounces = dsn.parse(POSTFIX_DSN)

    assert [b.recipient for b in bounces] == ["bia@exemplo.test"]
    assert bounces[0].message_id == "11111111-2222-3333-4444-555555555555"
    assert bounces[0].status == "5.2.1"
    assert bounces[0].diagnostic == "550 5.2.1 mailbox disabled"


def test_regular_reply_is_not_a_bounce():
    raw = b"From: ana@exemplo.test\r\nTo: bounces@carteiro.local\r\nSubject: Re: Pedido\r\n\r\nObrigada!\r\n"

    assert dsn.parse(raw) == []
