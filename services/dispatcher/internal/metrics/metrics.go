// Package metrics define as métricas Prometheus do dispatcher.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	Messages = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "carteiro_dispatcher_messages_total",
		Help: "Mensagens finalizadas pelo dispatcher, por resultado.",
	}, []string{"result"})

	SMTPAttempts = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "carteiro_dispatcher_smtp_attempts_total",
		Help: "Tentativas de entrega SMTP, por desfecho (ok, transient, permanent).",
	}, []string{"outcome"})

	SMTPDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "carteiro_dispatcher_smtp_duration_seconds",
		Help:    "Duração de uma tentativa SMTP completa (conexão até QUIT).",
		Buckets: []float64{0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 15},
	})

	Bounces = promauto.NewCounter(prometheus.CounterOpts{
		Name: "carteiro_dispatcher_bounces_total",
		Help: "Bounces recebidos do mailbox-worker.",
	})

	DeadLetters = promauto.NewCounter(prometheus.CounterOpts{
		Name: "carteiro_dispatcher_dead_letters_total",
		Help: "Mensagens ilegíveis enviadas para a DLQ.",
	})

	HandleErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "carteiro_dispatcher_handle_errors_total",
		Help: "Falhas técnicas ao processar um registro (será reprocessado).",
	}, []string{"topic"})
)
