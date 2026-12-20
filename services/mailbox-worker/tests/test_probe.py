from mailbox_worker.probe import Probe


class FakeClock:
    def __init__(self):
        self.now = 0.0

    def __call__(self):
        return self.now

    def sleep(self, seconds):
        self.now += seconds


class FakeApi:
    def __init__(self, status=202, final_status="SENT"):
        self.status = status
        self.final_status = final_status
        self.sent = []

    def send(self, key, to, subject, text):
        self.sent.append((key, to, subject))
        return self.status, {"id": "m-1", "status": "QUEUED"}

    def get(self, message_id):
        return 200, {"id": message_id, "status": self.final_status}


def probe(api, imap=lambda mid: True, pop=lambda mid: True, clock=None):
    clock = clock or FakeClock()
    return Probe(api, "canary@carteiro.local", imap, pop, timeout=5, poll=1, clock=clock, sleep=clock.sleep)


def test_successful_run_checks_every_protocol():
    calls = []
    api = FakeApi()
    clock = FakeClock()
    seen = iter([False, False, True])

    def imap(mid):
        calls.append(("imap", mid))
        return next(seen)

    def pop(mid):
        calls.append(("pop3", mid))
        return True

    result = probe(api, imap, pop, clock).run_once()

    assert result.success and result.stage == "done"
    assert result.latency == 2.0
    assert calls[-1] == ("pop3", "m-1")
    key, to, subject = api.sent[0]
    assert key.startswith("probe-") and to == "canary@carteiro.local" and subject.startswith("carteiro-probe")


def test_api_rejection_fails_at_api_stage():
    assert probe(FakeApi(status=503)).run_once().stage == "api"


def test_message_never_arriving_fails_at_imap_stage():
    assert probe(FakeApi(), imap=lambda mid: False).run_once().stage == "imap"


def test_imap_network_error_is_retried_until_timeout():
    def broken(mid):
        raise ConnectionRefusedError("imap fora")

    result = probe(FakeApi(), imap=broken).run_once()

    assert result.stage == "imap"


def test_missing_on_pop3_fails_at_pop3_stage():
    assert probe(FakeApi(), pop=lambda mid: False).run_once().stage == "pop3"


def test_status_must_reach_sent():
    assert probe(FakeApi(final_status="QUEUED")).run_once().stage == "status"
