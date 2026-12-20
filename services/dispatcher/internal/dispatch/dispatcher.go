// Package dispatch contém a regra de entrega: supressão, tentativas, classificação de falhas e
// publicação do resultado. Não conhece Kafka nem MySQL diretamente (ver as interfaces abaixo).
package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/GFaria0101/carteiro/services/dispatcher/internal/mail"
	"github.com/GFaria0101/carteiro/services/dispatcher/internal/metrics"
)

// Delivery é o estado da entrega guardado no MySQL.
type Delivery struct {
	MessageID string
	Recipient string
	Status    string
	Attempts  int
	LastCode  int
	Detail    string
	EventID   string // id do evento de resultado: reemitido igual em caso de reentrega
}

type Store interface {
	Begin(ctx context.Context, messageID, recipient string) (Delivery, error)
	SuppressionReason(ctx context.Context, address string) (string, bool, error)
	RecordAttempt(ctx context.Context, messageID string, attempt, code int, errText string, took time.Duration) error
	Finalize(ctx context.Context, d Delivery) error
	Suppress(ctx context.Context, address, reason, messageID string) error
	Find(ctx context.Context, messageID string) (Delivery, bool, error)
}

type Sender interface {
	Send(ctx context.Context, e mail.Email) (int, error)
}

type Publisher interface {
	Publish(ctx context.Context, topic, key string, value []byte) error
}

type Config struct {
	TopicDelivery string
	TopicDLQ      string
	MailFrom      string
	BounceFrom    string
	MailDomain    string
	MaxAttempts   int
	RetryBase     time.Duration
	RetryMax      time.Duration
}

type Dispatcher struct {
	cfg   Config
	store Store
	smtp  Sender
	pub   Publisher
	log   *slog.Logger
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
}

func New(cfg Config, store Store, smtp Sender, pub Publisher, log *slog.Logger) *Dispatcher {
	return &Dispatcher{cfg: cfg, store: store, smtp: smtp, pub: pub, log: log, now: time.Now, sleep: sleepCtx}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Backoff exponencial com teto: 500ms, 1s, 2s, 4s... até RetryMax.
func (d *Dispatcher) backoff(attempt int) time.Duration {
	wait := d.cfg.RetryBase << min(attempt-1, 16)
	if wait <= 0 || wait > d.cfg.RetryMax {
		return d.cfg.RetryMax
	}
	return wait
}

// HandleOutbound processa um registro de email.outbound. Erro devolvido = falha técnica: o offset
// não é confirmado e o registro volta. Conteúdo inválido não é erro: vai para a DLQ.
func (d *Dispatcher) HandleOutbound(ctx context.Context, key string, value []byte) error {
	var msg OutboundEmail
	if err := json.Unmarshal(value, &msg); err != nil || msg.MessageID == "" || msg.To == "" {
		return d.deadLetter(ctx, key, value, fmt.Sprintf("evento ilegível: %v", err))
	}
	if _, err := uuid.Parse(msg.MessageID); err != nil {
		return d.deadLetter(ctx, key, value, "messageId não é UUID")
	}
	log := d.log.With("carteiro.message_id", msg.MessageID, "carteiro.client", msg.Client)

	del, err := d.store.Begin(ctx, msg.MessageID, msg.To)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	if isFinal(del.Status) {
		// Reentrega do Kafka (ex.: queda antes do commit): não envia de novo, só reemite o resultado
		log.Info("mensagem já finalizada, reemitindo resultado", "status", del.Status)
		return d.emit(ctx, del)
	}

	address := strings.ToLower(strings.TrimSpace(msg.To))
	if reason, suppressed, err := d.store.SuppressionReason(ctx, address); err != nil {
		return fmt.Errorf("supressão: %w", err)
	} else if suppressed {
		del.Status, del.Detail = StatusSuppressed, "Destinatário na lista de supressão ("+reason+")"
		log.Info("destinatário suprimido", "reason", reason)
		return d.finish(ctx, del)
	}

	email := mail.Email{
		MessageID: msg.MessageID, From: d.cfg.MailFrom, Envelope: d.cfg.BounceFrom, To: msg.To,
		Subject: msg.Subject, Text: msg.Text, Domain: d.cfg.MailDomain, Date: d.now(),
	}
	for del.Attempts < d.cfg.MaxAttempts {
		del.Attempts++
		start := d.now()
		code, sendErr := d.smtp.Send(ctx, email)
		took := d.now().Sub(start)
		metrics.SMTPDuration.Observe(took.Seconds())

		var se *mail.SendError
		errText := ""
		if sendErr != nil {
			errText = truncate(sendErr.Error(), 500)
			if errors.As(sendErr, &se) {
				code = se.Code
			}
		}
		if err := d.store.RecordAttempt(ctx, msg.MessageID, del.Attempts, code, errText, took); err != nil {
			return fmt.Errorf("registrar tentativa: %w", err)
		}
		del.LastCode = code

		switch {
		case sendErr == nil:
			metrics.SMTPAttempts.WithLabelValues("ok").Inc()
			del.Status, del.Detail = StatusSent, fmt.Sprintf("Aceita pelo servidor SMTP na tentativa %d", del.Attempts)
			log.Info("mensagem entregue ao SMTP", "attempts", del.Attempts, "carteiro.smtp_code", code)
			return d.finish(ctx, del)
		case se != nil && se.Permanent:
			metrics.SMTPAttempts.WithLabelValues("permanent").Inc()
			del.Status, del.Detail = StatusFailed, "Recusa permanente: "+errText
			log.Warn("recusa permanente do SMTP", "carteiro.smtp_code", code, "error.message", errText)
			if code == 550 || code == 551 {
				// Caixa inexistente: não adianta tentar de novo no futuro
				if err := d.store.Suppress(ctx, address, "hard-bounce-smtp", msg.MessageID); err != nil {
					return fmt.Errorf("suprimir: %w", err)
				}
			}
			return d.finish(ctx, del)
		default:
			metrics.SMTPAttempts.WithLabelValues("transient").Inc()
			if del.Attempts >= d.cfg.MaxAttempts {
				break
			}
			wait := d.backoff(del.Attempts)
			log.Warn("falha temporária no SMTP, nova tentativa", "attempt", del.Attempts, "wait_ms", wait.Milliseconds(), "error.message", errText)
			if err := d.sleep(ctx, wait); err != nil {
				return err
			}
		}
	}
	del.Status, del.Detail = StatusFailed, fmt.Sprintf("Tentativas esgotadas (%d)", del.Attempts)
	log.Warn("tentativas esgotadas", "attempts", del.Attempts, "carteiro.smtp_code", del.LastCode)
	return d.finish(ctx, del)
}

// HandleBounce processa um bounce lido pelo mailbox-worker: suprime o endereço e, se a mensagem
// for nossa, publica BOUNCED para a API.
func (d *Dispatcher) HandleBounce(ctx context.Context, key string, value []byte) error {
	var b Bounce
	if err := json.Unmarshal(value, &b); err != nil || b.Recipient == "" || b.EventID == "" {
		return d.deadLetter(ctx, key, value, fmt.Sprintf("bounce ilegível: %v", err))
	}
	metrics.Bounces.Inc()
	address := strings.ToLower(strings.TrimSpace(b.Recipient))
	permanent := strings.HasPrefix(b.Status, "5")
	if permanent {
		if err := d.store.Suppress(ctx, address, "hard-bounce-dsn", b.MessageID); err != nil {
			return fmt.Errorf("suprimir: %w", err)
		}
	}
	if b.MessageID == "" {
		d.log.Info("bounce sem mensagem associada", "recipient", address, "dsn.status", b.Status)
		return nil
	}
	del, found, err := d.store.Find(ctx, b.MessageID)
	if err != nil {
		return fmt.Errorf("buscar entrega: %w", err)
	}
	if !found || !permanent {
		d.log.Info("bounce registrado sem mudança de estado", "carteiro.message_id", b.MessageID, "known", found, "dsn.status", b.Status)
		return nil
	}
	if del.Status == StatusSuppressed || del.Status == StatusFailed {
		// A mensagem nunca foi aceita por um servidor SMTP: um DSN para ela não muda o resultado
		d.log.Info("bounce ignorado: mensagem não foi entregue ao SMTP", "carteiro.message_id", b.MessageID,
			"carteiro.status", del.Status, "dsn.status", b.Status)
		return nil
	}
	if del.Status != StatusBounced {
		del.Status = StatusBounced
		del.Detail = truncate(fmt.Sprintf("Bounce %s: %s", b.Status, b.Diagnostic), 500)
		// O id do evento vem do bounce: o mesmo DSN lido duas vezes gera o mesmo evento
		del.EventID = b.EventID
		if err := d.store.Finalize(ctx, del); err != nil {
			return fmt.Errorf("finalizar bounce: %w", err)
		}
		metrics.Messages.WithLabelValues(StatusBounced).Inc()
	}
	return d.emit(ctx, del)
}

func (d *Dispatcher) finish(ctx context.Context, del Delivery) error {
	del.EventID = uuid.NewString()
	if err := d.store.Finalize(ctx, del); err != nil {
		return fmt.Errorf("finalizar: %w", err)
	}
	metrics.Messages.WithLabelValues(del.Status).Inc()
	return d.emit(ctx, del)
}

func (d *Dispatcher) emit(ctx context.Context, del Delivery) error {
	ev := DeliveryEvent{
		EventID: del.EventID, MessageID: del.MessageID, Status: del.Status, Attempts: del.Attempts,
		Detail: del.Detail, OccurredAt: d.now().UTC(),
	}
	if del.LastCode > 0 {
		code := del.LastCode
		ev.SMTPCode = &code
	}
	payload, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	if err := d.pub.Publish(ctx, d.cfg.TopicDelivery, del.MessageID, payload); err != nil {
		return fmt.Errorf("publicar resultado: %w", err)
	}
	return nil
}

func (d *Dispatcher) deadLetter(ctx context.Context, key string, value []byte, reason string) error {
	metrics.DeadLetters.Inc()
	d.log.Warn("registro enviado para a DLQ", "key", key, "reason", reason)
	if err := d.pub.Publish(ctx, d.cfg.TopicDLQ, key, value); err != nil {
		return fmt.Errorf("publicar na DLQ: %w", err)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
