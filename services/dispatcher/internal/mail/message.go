// Package mail monta mensagens RFC 5322 e as entrega por SMTP.
package mail

import (
	"bytes"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"time"
)

// Email é o que o dispatcher entrega. MessageID é o id da mensagem na API.
type Email struct {
	MessageID string
	From      string // cabeçalho From
	Envelope  string // MAIL FROM (endereço de bounce)
	To        string
	Subject   string
	Text      string
	Domain    string
	Date      time.Time
}

// HeaderID é o cabeçalho que liga o e-mail entregue (e o bounce que volta) à mensagem da API.
const HeaderID = "X-Carteiro-Id"

// Build gera a mensagem com quebras CRLF. Rejeita CR/LF em campos que viram cabeçalho, mesmo que a
// API já valide: o dispatcher não confia no conteúdo do tópico.
func Build(e Email) ([]byte, error) {
	for name, v := range map[string]string{"to": e.To, "subject": e.Subject, "from": e.From, "id": e.MessageID} {
		if strings.ContainsAny(v, "\r\n") {
			return nil, fmt.Errorf("campo %s contém quebra de linha", name)
		}
	}
	if _, err := mail.ParseAddress(e.To); err != nil {
		return nil, fmt.Errorf("destinatário inválido: %w", err)
	}

	var b bytes.Buffer
	header := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	header("From", e.From)
	header("To", e.To)
	header("Subject", mime.QEncoding.Encode("utf-8", e.Subject))
	header("Date", e.Date.Format(time.RFC1123Z))
	header("Message-ID", fmt.Sprintf("<%s@%s>", e.MessageID, e.Domain))
	header(HeaderID, e.MessageID)
	header("MIME-Version", "1.0")
	header("Content-Type", `text/plain; charset="utf-8"`)
	header("Content-Transfer-Encoding", "quoted-printable")
	header("Auto-Submitted", "auto-generated")
	b.WriteString("\r\n")

	qp := quotedprintable.NewWriter(&b)
	text := strings.ReplaceAll(strings.ReplaceAll(e.Text, "\r\n", "\n"), "\n", "\r\n")
	if _, err := qp.Write([]byte(text)); err != nil {
		return nil, err
	}
	if err := qp.Close(); err != nil {
		return nil, err
	}
	b.WriteString("\r\n")
	return b.Bytes(), nil
}
