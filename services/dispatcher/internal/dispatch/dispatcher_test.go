package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GFaria0101/carteiro/services/dispatcher/internal/mail"
)

// ---- dublês ----

type fakeStore struct {
	mu         sync.Mutex
	deliveries map[string]Delivery
	suppressed map[string]string
	attempts   []int
	failBegin  error
}

func newStore() *fakeStore {
	return &fakeStore{deliveries: map[string]Delivery{}, suppressed: map[string]string{}}
}

func (s *fakeStore) Begin(_ context.Context, id, rcpt string) (Delivery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failBegin != nil {
		return Delivery{}, s.failBegin
	}
	d, ok := s.deliveries[id]
	if !ok {
		d = Delivery{MessageID: id, Recipient: rcpt, Status: StatusPending}
		s.deliveries[id] = d
	}
	return d, nil
}
func (s *fakeStore) SuppressionReason(_ context.Context, a string) (string, bool, error) {
	r, ok := s.suppressed[a]
	return r, ok, nil
}
func (s *fakeStore) RecordAttempt(_ context.Context, _ string, attempt, _ int, _ string, _ time.Duration) error {
	s.attempts = append(s.attempts, attempt)
	return nil
}
func (s *fakeStore) Finalize(_ context.Context, d Delivery) error {
	s.deliveries[d.MessageID] = d
	return nil
}
func (s *fakeStore) Suppress(_ context.Context, a, r, _ string) error {
	if _, ok := s.suppressed[a]; !ok {
		s.suppressed[a] = r
	}
	return nil
}
func (s *fakeStore) Find(_ context.Context, id string) (Delivery, bool, error) {
	d, ok := s.deliveries[id]
	return d, ok, nil
}

type fakeSender struct {
	replies []error // uma resposta por tentativa; nil = sucesso
	sent    int
}

func (f *fakeSender) Send(_ context.Context, _ mail.Email) (int, error) {
	i := f.sent
	f.sent++
	if i < len(f.replies) && f.replies[i] != nil {
		return 0, f.replies[i]
	}
	return 250, nil
}

type published struct {
	topic, key string
	value      []byte
}

type fakePub struct {
	out  []published
	fail error
}

func (p *fakePub) Publish(_ context.Context, topic, key string, value []byte) error {
	if p.fail != nil {
		return p.fail
	}
	p.out = append(p.out, published{topic, key, value})
	return nil
}

func (p *fakePub) events(t *testing.T) []DeliveryEvent {
	t.Helper()
	var evs []DeliveryEvent
	for _, m := range p.out {
		if m.topic != "email.delivery" {
			continue
		}
		var ev DeliveryEvent
		if err := json.Unmarshal(m.value, &ev); err != nil {
			t.Fatal(err)
		}
		evs = append(evs, ev)
	}
	return evs
}

const msgID = "0b76a801-50d0-4cad-ab27-bf9f823cf1d1"

func setup(replies ...error) (*Dispatcher, *fakeStore, *fakeSender, *fakePub, *[]time.Duration) {
	st, snd, pub := newStore(), &fakeSender{replies: replies}, &fakePub{}
	d := New(Config{
		TopicDelivery: "email.delivery", TopicDLQ: "email.outbound.dlq", MailFrom: "x@carteiro.local",
		BounceFrom: "bounces@carteiro.local", MailDomain: "carteiro.local", MaxAttempts: 3,
		RetryBase: 500 * time.Millisecond, RetryMax: 30 * time.Second,
	}, st, snd, pub, slog.New(slog.NewTextHandler(io.Discard, nil)))
	var waits []time.Duration
	d.sleep = func(_ context.Context, w time.Duration) error { waits = append(waits, w); return nil }
	return d, st, snd, pub, &waits
}

func outbound(to string) []byte {
	b, _ := json.Marshal(OutboundEmail{EventID: "e1", MessageID: msgID, Client: "loja", To: to, Subject: "Oi", Text: "corpo"})
	return b
}

// ---- cenários ----

func TestSuccessfulDeliveryPublishesSent(t *testing.T) {
	d, st, snd, pub, _ := setup()
	if err := d.HandleOutbound(context.Background(), msgID, outbound("ana@exemplo.test")); err != nil {
		t.Fatal(err)
	}
	evs := pub.events(t)
	if snd.sent != 1 || len(evs) != 1 || evs[0].Status != StatusSent || *evs[0].SMTPCode != 250 {
		t.Fatalf("sent=%d eventos=%+v", snd.sent, evs)
	}
	if st.deliveries[msgID].EventID != evs[0].EventID {
		t.Fatal("eventId publicado diferente do gravado")
	}
}

func TestRedeliveryAfterFinalDoesNotSendAgain(t *testing.T) {
	d, _, snd, pub, _ := setup()
	ctx := context.Background()
	d.HandleOutbound(ctx, msgID, outbound("ana@exemplo.test"))
	d.HandleOutbound(ctx, msgID, outbound("ana@exemplo.test"))

	evs := pub.events(t)
	if snd.sent != 1 {
		t.Fatalf("enviou %d vezes", snd.sent)
	}
	if len(evs) != 2 || evs[0].EventID != evs[1].EventID {
		t.Fatalf("reemissão deveria repetir o mesmo eventId: %+v", evs)
	}
}

func TestSuppressedRecipientIsNotContacted(t *testing.T) {
	d, st, snd, pub, _ := setup()
	st.suppressed["ana@exemplo.test"] = "hard-bounce-dsn"
	d.HandleOutbound(context.Background(), msgID, outbound("Ana@Exemplo.test"))

	if snd.sent != 0 {
		t.Fatal("não deveria conectar no SMTP")
	}
	if evs := pub.events(t); evs[0].Status != StatusSuppressed || evs[0].SMTPCode != nil {
		t.Fatalf("%+v", evs)
	}
}

func TestTransientFailureIsRetriedWithBackoff(t *testing.T) {
	temp := &mail.SendError{Code: 451, Err: errors.New("try later")}
	d, st, snd, pub, waits := setup(temp, temp)
	d.HandleOutbound(context.Background(), msgID, outbound("ana@exemplo.test"))

	if snd.sent != 3 || pub.events(t)[0].Status != StatusSent {
		t.Fatalf("sent=%d", snd.sent)
	}
	if want := []time.Duration{500 * time.Millisecond, time.Second}; len(*waits) != 2 || (*waits)[0] != want[0] || (*waits)[1] != want[1] {
		t.Fatalf("esperas %v", *waits)
	}
	if len(st.attempts) != 3 || st.deliveries[msgID].Attempts != 3 {
		t.Fatalf("tentativas %v", st.attempts)
	}
}

func TestExhaustedRetriesFail(t *testing.T) {
	temp := &mail.SendError{Err: errors.New("connection refused")}
	d, _, snd, pub, _ := setup(temp, temp, temp)
	d.HandleOutbound(context.Background(), msgID, outbound("ana@exemplo.test"))

	ev := pub.events(t)[0]
	if snd.sent != 3 || ev.Status != StatusFailed || !strings.Contains(ev.Detail, "esgotadas") {
		t.Fatalf("sent=%d ev=%+v", snd.sent, ev)
	}
}

func TestUnknownMailboxFailsAndSuppresses(t *testing.T) {
	perm := &mail.SendError{Code: 550, Permanent: true, Err: errors.New("5.1.1 user unknown")}
	d, st, snd, pub, _ := setup(perm)
	d.HandleOutbound(context.Background(), msgID, outbound("nao.existe@exemplo.test"))

	ev := pub.events(t)[0]
	if snd.sent != 1 || ev.Status != StatusFailed || *ev.SMTPCode != 550 {
		t.Fatalf("sent=%d ev=%+v", snd.sent, ev)
	}
	if st.suppressed["nao.existe@exemplo.test"] != "hard-bounce-smtp" {
		t.Fatal("endereço deveria entrar na supressão")
	}
}

func TestPolicyRejectionFailsWithoutSuppressing(t *testing.T) {
	perm := &mail.SendError{Code: 554, Permanent: true, Err: errors.New("5.7.1 rejected")}
	d, st, _, _, _ := setup(perm)
	d.HandleOutbound(context.Background(), msgID, outbound("ana@exemplo.test"))
	if len(st.suppressed) != 0 {
		t.Fatal("554 não indica caixa inexistente")
	}
}

func TestUnreadableEventGoesToDLQ(t *testing.T) {
	d, _, snd, pub, _ := setup()
	if err := d.HandleOutbound(context.Background(), "k", []byte("{quebrado")); err != nil {
		t.Fatal(err)
	}
	if snd.sent != 0 || len(pub.out) != 1 || pub.out[0].topic != "email.outbound.dlq" {
		t.Fatalf("%+v", pub.out)
	}
}

func TestTechnicalFailureIsReturnedForRetry(t *testing.T) {
	d, st, _, _, _ := setup()
	st.failBegin = errors.New("mysql fora")
	if err := d.HandleOutbound(context.Background(), msgID, outbound("ana@exemplo.test")); err == nil {
		t.Fatal("esperava erro para o registro ser reprocessado")
	}
}

func TestPublishFailureIsReturnedForRetry(t *testing.T) {
	d, _, _, pub, _ := setup()
	pub.fail = errors.New("kafka fora")
	if err := d.HandleOutbound(context.Background(), msgID, outbound("ana@exemplo.test")); err == nil {
		t.Fatal("esperava erro: o offset não pode ser confirmado sem publicar o resultado")
	}
}

func bounce(eventID, status string) []byte {
	b, _ := json.Marshal(Bounce{EventID: eventID, MessageID: msgID, Recipient: "Ana@exemplo.test", Status: status, Diagnostic: "550 5.1.1 user unknown"})
	return b
}

func TestHardBounceSuppressesAndPublishesBounced(t *testing.T) {
	d, st, _, pub, _ := setup()
	ctx := context.Background()
	d.HandleOutbound(ctx, msgID, outbound("ana@exemplo.test"))
	d.HandleBounce(ctx, msgID, bounce("b-1", "5.1.1"))
	d.HandleBounce(ctx, msgID, bounce("b-1", "5.1.1"))

	evs := pub.events(t)
	if len(evs) != 3 || evs[1].Status != StatusBounced || evs[1].EventID != "b-1" || evs[2].EventID != "b-1" {
		t.Fatalf("%+v", evs)
	}
	if st.suppressed["ana@exemplo.test"] != "hard-bounce-dsn" {
		t.Fatal("bounce permanente deveria suprimir")
	}
}

func TestBounceForMessageNeverSentKeepsResult(t *testing.T) {
	d, st, _, pub, _ := setup()
	ctx := context.Background()
	st.suppressed["ana@exemplo.test"] = "hard-bounce-dsn"
	d.HandleOutbound(ctx, msgID, outbound("ana@exemplo.test"))
	d.HandleBounce(ctx, msgID, bounce("b-3", "5.1.1"))

	evs := pub.events(t)
	if len(evs) != 1 || evs[0].Status != StatusSuppressed || st.deliveries[msgID].Status != StatusSuppressed {
		t.Fatalf("mensagem suprimida não pode virar BOUNCED: %+v", evs)
	}
}

func TestSoftBounceDoesNotSuppress(t *testing.T) {
	d, st, _, pub, _ := setup()
	ctx := context.Background()
	d.HandleOutbound(ctx, msgID, outbound("ana@exemplo.test"))
	d.HandleBounce(ctx, msgID, bounce("b-2", "4.2.2"))

	if len(st.suppressed) != 0 || len(pub.events(t)) != 1 {
		t.Fatal("bounce temporário não muda estado nem suprime")
	}
}

func TestBackoffIsCapped(t *testing.T) {
	d, _, _, _, _ := setup()
	if d.backoff(1) != 500*time.Millisecond || d.backoff(4) != 4*time.Second || d.backoff(40) != 30*time.Second {
		t.Fatal(d.backoff(1), d.backoff(4), d.backoff(40))
	}
}
