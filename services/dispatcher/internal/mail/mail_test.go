package mail

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func sample() Email {
	return Email{
		MessageID: "0b76a801-50d0-4cad-ab27-bf9f823cf1d1",
		From:      "Carteiro <nao-responda@carteiro.local>",
		Envelope:  "bounces@carteiro.local",
		To:        "ana@exemplo.test",
		Subject:   "Pedido confirmado ✓",
		Text:      "Olá, Ana!\nSeu pedido saiu para entrega.",
		Domain:    "carteiro.local",
		Date:      time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC),
	}
}

func TestBuildHeadersAndEncoding(t *testing.T) {
	raw, err := Build(sample())
	if err != nil {
		t.Fatal(err)
	}
	msg := string(raw)
	for _, want := range []string{
		"Message-ID: <0b76a801-50d0-4cad-ab27-bf9f823cf1d1@carteiro.local>\r\n",
		"X-Carteiro-Id: 0b76a801-50d0-4cad-ab27-bf9f823cf1d1\r\n",
		"Subject: =?utf-8?q?Pedido_confirmado_=E2=9C=93?=\r\n",
		"Content-Transfer-Encoding: quoted-printable\r\n",
		"Ol=C3=A1, Ana!\r\n",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("mensagem sem %q:\n%s", want, msg)
		}
	}
	if strings.Contains(strings.ReplaceAll(msg, "\r\n", ""), "\n") {
		t.Error("há quebra de linha LF sem CR")
	}
}

func TestBuildRejectsHeaderInjection(t *testing.T) {
	e := sample()
	e.Subject = "Oi\r\nBcc: todos@exemplo.test"
	if _, err := Build(e); err == nil {
		t.Fatal("esperava erro para assunto com CRLF")
	}
}

// fakeSMTP responde com o código pedido no RCPT TO e registra o DATA recebido.
func fakeSMTP(t *testing.T, rcptReply string) (addr string, data chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	data = make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		w := func(s string) { fmt.Fprintf(conn, "%s\r\n", s) }
		w("220 fake ESMTP")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			cmd := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(cmd, "EHLO"):
				w("250-fake")
				w("250 8BITMIME")
			case strings.HasPrefix(cmd, "MAIL FROM"):
				w("250 ok")
			case strings.HasPrefix(cmd, "RCPT TO"):
				w(rcptReply)
			case cmd == "DATA":
				w("354 go ahead")
				var b strings.Builder
				for {
					l, err := r.ReadString('\n')
					if err != nil || l == ".\r\n" {
						break
					}
					b.WriteString(l)
				}
				data <- b.String()
				w("250 queued")
			case cmd == "QUIT":
				w("221 bye")
				return
			default:
				w("502 unknown")
			}
		}
	}()
	return ln.Addr().String(), data
}

func sender(t *testing.T, addr string) *SMTPSender {
	host, port, _ := net.SplitHostPort(addr)
	var p int
	fmt.Sscan(port, &p)
	return NewSMTPSender(SMTPConfig{Host: host, Port: p, Helo: "test", Timeout: 3 * time.Second})
}

func TestSendDeliversMessage(t *testing.T) {
	addr, data := fakeSMTP(t, "250 ok")
	code, err := sender(t, addr).Send(context.Background(), sample())
	if err != nil || code != 250 {
		t.Fatalf("code=%d err=%v", code, err)
	}
	if got := <-data; !strings.Contains(got, "X-Carteiro-Id: 0b76a801") {
		t.Errorf("DATA sem cabeçalho de rastreio: %s", got)
	}
}

func TestSendClassifiesPermanentAndTransientReplies(t *testing.T) {
	cases := []struct {
		reply     string
		code      int
		permanent bool
	}{
		{"550 5.1.1 user unknown", 550, true},
		{"452 4.2.2 mailbox full", 452, false},
	}
	for _, tc := range cases {
		addr, _ := fakeSMTP(t, tc.reply)
		_, err := sender(t, addr).Send(context.Background(), sample())
		var se *SendError
		if !errors.As(err, &se) {
			t.Fatalf("%s: esperava SendError, veio %v", tc.reply, err)
		}
		if se.Code != tc.code || se.Permanent != tc.permanent {
			t.Errorf("%s: code=%d permanent=%v", tc.reply, se.Code, se.Permanent)
		}
	}
}

func TestConnectionRefusedIsTransient(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	_, err := sender(t, addr).Send(context.Background(), sample())
	var se *SendError
	if !errors.As(err, &se) || se.Permanent || se.Code != 0 {
		t.Fatalf("esperava falha temporária sem código, veio %#v", err)
	}
}
