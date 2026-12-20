import json

import pytest

from mailbox_worker import fake_bounce
from mailbox_worker.bounces import BounceProcessor

DSN = fake_bounce.build("0b76a801-50d0-4cad-ab27-bf9f823cf1d1", "ana@exemplo.test", "b@x").as_bytes()
REPLY = b"From: ana@exemplo.test\r\nSubject: Re: oi\r\n\r\nobrigada\r\n"


def test_publishes_bounce_then_marks_seen():
    order = []
    processor = BounceProcessor(
        fetch_unseen=lambda: [(b"1", DSN), (b"2", REPLY)],
        mark_seen=lambda uids: order.append(("seen", uids)),
        publish=lambda records: order.append(("publish", records)),
    )

    assert processor.run_once() == 1

    assert order[0][0] == "publish"
    key, value = order[0][1][0]
    payload = json.loads(value)
    assert key == "0b76a801-50d0-4cad-ab27-bf9f823cf1d1"
    assert payload["recipient"] == "ana@exemplo.test" and payload["status"] == "5.1.1"
    assert order[1] == ("seen", [b"1"])
    assert order[2] == ("seen", [b"2"])


def test_kafka_failure_leaves_message_unseen_for_next_run():
    seen = []

    def failing(records):
        raise RuntimeError("kafka fora")

    processor = BounceProcessor(lambda: [(b"1", DSN)], seen.extend, failing)

    with pytest.raises(RuntimeError):
        processor.run_once()
    assert seen == []
