// Dispatcher do Carteiro: consome email.outbound, entrega via SMTP e publica o resultado em
// email.delivery. Também consome email.bounce para manter a lista de supressão.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/GFaria0101/carteiro/services/dispatcher/internal/config"
	"github.com/GFaria0101/carteiro/services/dispatcher/internal/dispatch"
	"github.com/GFaria0101/carteiro/services/dispatcher/internal/kafkax"
	"github.com/GFaria0101/carteiro/services/dispatcher/internal/logx"
	"github.com/GFaria0101/carteiro/services/dispatcher/internal/mail"
	"github.com/GFaria0101/carteiro/services/dispatcher/internal/store"
)

const shutdownGrace = 20 * time.Second

func main() {
	// Imagem distroless não tem shell nem wget: o próprio binário faz o healthcheck do contêiner
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	cfg, err := config.Load()
	log := logx.New(os.Stdout, "carteiro-dispatcher", cfg.Version)
	if err != nil {
		log.Error("configuração inválida", "error.message", err)
		os.Exit(2)
	}

	stopCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// O trabalho em andamento ganha um prazo depois do sinal antes de ser cancelado
	workCtx, cancelWork := context.WithCancel(context.Background())
	go func() {
		<-stopCtx.Done()
		time.Sleep(shutdownGrace)
		cancelWork()
	}()

	db, err := store.Open(cfg.MySQLDSN)
	if err != nil {
		log.Error("mysql", "error.message", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := waitFor(stopCtx, func(ctx context.Context) error { return db.Migrate(ctx) }); err != nil {
		log.Error("migração do mysql", "error.message", err)
		os.Exit(1)
	}
	log.Info("mysql pronto")

	sec := kafkax.Security{Protocol: cfg.KafkaSecurityProtocol, Username: cfg.KafkaSASLUsername, Password: cfg.KafkaSASLPassword}
	pub := kafkax.NewPublisher(cfg.KafkaBrokers, sec)
	defer pub.Close()

	sender := mail.NewSMTPSender(mail.SMTPConfig{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername, Password: cfg.SMTPPassword,
		StartTLS: cfg.SMTPStartTLS, Helo: cfg.SMTPHelo, Timeout: cfg.SMTPTimeout,
	})
	d := dispatch.New(dispatch.Config{
		TopicDelivery: cfg.TopicDelivery, TopicDLQ: cfg.TopicDLQ, MailFrom: cfg.MailFrom,
		BounceFrom: cfg.BounceFrom, MailDomain: cfg.MailDomain, MaxAttempts: cfg.MaxAttempts,
		RetryBase: cfg.RetryBase, RetryMax: cfg.RetryMax,
	}, db, sender, pub, log)

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: routes(db), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http", "error.message", err)
		}
	}()

	var wg sync.WaitGroup
	for i := 0; i < cfg.Workers; i++ {
		r := kafkax.NewReader(cfg.KafkaBrokers, cfg.GroupID, cfg.TopicOutbound, sec)
		wg.Go(func() {
			defer r.Close()
			kafkax.Consume(stopCtx, workCtx, r, d.HandleOutbound, log)
		})
	}
	bounces := kafkax.NewReader(cfg.KafkaBrokers, cfg.GroupID+"-bounces", cfg.TopicBounce, sec)
	wg.Go(func() {
		defer bounces.Close()
		kafkax.Consume(stopCtx, workCtx, bounces, d.HandleBounce, log)
	})
	log.Info("dispatcher iniciado", "workers", cfg.Workers, "carteiro.smtp_host", cfg.SMTPHost, "brokers", cfg.KafkaBrokers)

	<-stopCtx.Done()
	log.Info("encerrando: aguardando mensagens em andamento")
	wg.Wait()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	cancelWork()
	log.Info("dispatcher encerrado")
}

func routes(db *store.MySQL) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			http.Error(w, "mysql indisponível", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	return mux
}

// waitFor repete a operação até ela funcionar: na subida, o MySQL pode ainda não aceitar conexões.
func waitFor(ctx context.Context, op func(context.Context) error) error {
	deadline := time.Now().Add(2 * time.Minute)
	for {
		attemptCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := op(attemptCtx)
		cancel()
		if err == nil || ctx.Err() != nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(2 * time.Second)
	}
}

func healthcheck() int {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":9102"
	}
	if addr[0] == ':' {
		addr = "127.0.0.1" + addr
	}
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + addr + "/readyz")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
