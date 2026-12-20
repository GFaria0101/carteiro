// Package kafkax liga o dispatcher ao Kafka (ou ao endpoint Kafka do Azure Event Hubs).
package kafkax

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"github.com/segmentio/kafka-go/sasl/plain"

	"github.com/GFaria0101/carteiro/services/dispatcher/internal/metrics"
)

type Security struct {
	Protocol string // PLAINTEXT ou SASL_SSL
	Username string // no Event Hubs: "$ConnectionString"
	Password string
}

func (s Security) parts() (sasl.Mechanism, *tls.Config) {
	if s.Protocol != "SASL_SSL" {
		return nil, nil
	}
	return plain.Mechanism{Username: s.Username, Password: s.Password}, &tls.Config{MinVersion: tls.VersionTLS12}
}

func NewReader(brokers []string, group, topic string, sec Security) *kafka.Reader {
	mech, tlsCfg := sec.parts()
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        group,
		Topic:          topic,
		MinBytes:       1,
		MaxBytes:       10 << 20,
		MaxWait:        500 * time.Millisecond,
		StartOffset:    kafka.FirstOffset,
		CommitInterval: 0, // commit síncrono, só depois de processar
		Dialer:         &kafka.Dialer{Timeout: 10 * time.Second, DualStack: true, SASLMechanism: mech, TLS: tlsCfg},
	})
}

// Publisher escreve com acks de todas as réplicas e o mesmo particionador (murmur2) do cliente Java,
// para que a chave messageId caia na mesma partição em qualquer linguagem.
type Publisher struct {
	w *kafka.Writer
}

func NewPublisher(brokers []string, sec Security) *Publisher {
	mech, tlsCfg := sec.parts()
	return &Publisher{w: &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Balancer:               &kafka.Murmur2Balancer{},
		RequiredAcks:           kafka.RequireAll,
		BatchTimeout:           5 * time.Millisecond,
		WriteTimeout:           10 * time.Second,
		AllowAutoTopicCreation: false,
		Transport:              &kafka.Transport{SASL: mech, TLS: tlsCfg, DialTimeout: 10 * time.Second},
	}}
}

func (p *Publisher) Publish(ctx context.Context, topic, key string, value []byte) error {
	return p.w.WriteMessages(ctx, kafka.Message{Topic: topic, Key: []byte(key), Value: value})
}

func (p *Publisher) Close() error { return p.w.Close() }

type Handler func(ctx context.Context, key string, value []byte) error

// Consume busca, processa e só então confirma cada registro. Falha técnica é repetida no lugar,
// com espera crescente: a partição para, mas a ordem por messageId é preservada.
func Consume(fetchCtx, workCtx context.Context, r *kafka.Reader, handle Handler, log *slog.Logger) {
	topic := r.Config().Topic
	for {
		m, err := r.FetchMessage(fetchCtx)
		if err != nil {
			if fetchCtx.Err() != nil {
				return
			}
			log.Warn("falha ao buscar do Kafka", "topic", topic, "error.message", err)
			sleep(fetchCtx, time.Second)
			continue
		}
		wait := 500 * time.Millisecond
		for {
			err := handle(workCtx, string(m.Key), m.Value)
			if err == nil {
				break
			}
			if workCtx.Err() != nil {
				return
			}
			metrics.HandleErrors.WithLabelValues(topic).Inc()
			log.Error("falha técnica ao processar registro; nova tentativa", "topic", topic,
				"partition", m.Partition, "offset", m.Offset, "wait_ms", wait.Milliseconds(), "error.message", err)
			sleep(workCtx, wait)
			wait = min(wait*2, 30*time.Second)
		}
		if err := r.CommitMessages(workCtx, m); err != nil && !errors.Is(err, context.Canceled) {
			log.Warn("falha ao confirmar offset (registro poderá ser reprocessado)", "topic", topic, "error.message", err)
		}
	}
}

func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}
