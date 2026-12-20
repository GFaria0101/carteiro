package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"strconv"
	"time"
)

// SendError classifica a falha: códigos 5xx são permanentes (não adianta tentar de novo), 4xx e
// falhas de rede são temporárias.
type SendError struct {
	Code      int // 0 quando não houve resposta SMTP (rede, timeout)
	Permanent bool
	Err       error
}

func (e *SendError) Error() string {
	if e.Code > 0 {
		return fmt.Sprintf("smtp %d: %v", e.Code, e.Err)
	}
	return e.Err.Error()
}

func (e *SendError) Unwrap() error { return e.Err }

func classify(err error) *SendError {
	var tp *textproto.Error
	if errors.As(err, &tp) {
		return &SendError{Code: tp.Code, Permanent: tp.Code >= 500, Err: err}
	}
	return &SendError{Err: err}
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	StartTLS bool
	Helo     string
	Timeout  time.Duration
}

type SMTPSender struct {
	cfg SMTPConfig
}

func NewSMTPSender(cfg SMTPConfig) *SMTPSender { return &SMTPSender{cfg: cfg} }

// Send entrega uma mensagem e devolve o código final do servidor (250 em caso de sucesso).
func (s *SMTPSender) Send(ctx context.Context, e Email) (int, error) {
	body, err := Build(e)
	if err != nil {
		return 0, &SendError{Permanent: true, Err: err}
	}
	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	dialer := net.Dialer{Timeout: s.cfg.Timeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return 0, classify(err)
	}
	deadline := time.Now().Add(s.cfg.Timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)

	c, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		conn.Close()
		return 0, classify(err)
	}
	defer c.Close()

	steps := []func() error{
		func() error { return c.Hello(s.cfg.Helo) },
		func() error {
			if !s.cfg.StartTLS {
				return nil
			}
			return c.StartTLS(&tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12})
		},
		func() error {
			if s.cfg.Username == "" {
				return nil
			}
			return c.Auth(smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host))
		},
		func() error { return c.Mail(e.Envelope) },
		func() error { return c.Rcpt(e.To) },
		func() error {
			w, err := c.Data()
			if err != nil {
				return err
			}
			if _, err := w.Write(body); err != nil {
				return err
			}
			return w.Close()
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return 0, classify(err)
		}
	}
	// QUIT com erro depois do DATA aceito não desfaz a entrega
	_ = c.Quit()
	return 250, nil
}
