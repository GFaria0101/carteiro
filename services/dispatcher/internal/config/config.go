// Package config lê a configuração do dispatcher das variáveis de ambiente.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	KafkaBrokers          []string
	KafkaSecurityProtocol string // PLAINTEXT ou SASL_SSL (Event Hubs)
	KafkaSASLUsername     string
	KafkaSASLPassword     string
	GroupID               string
	TopicOutbound         string
	TopicDelivery         string
	TopicBounce           string
	TopicDLQ              string
	Workers               int

	MySQLDSN string

	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPStartTLS bool
	SMTPHelo     string
	SMTPTimeout  time.Duration
	MailFrom     string // remetente visível
	BounceFrom   string // envelope (MAIL FROM): para onde voltam os bounces
	MailDomain   string // domínio do Message-ID

	MaxAttempts int
	RetryBase   time.Duration
	RetryMax    time.Duration

	HTTPAddr string
	Version  string
}

func Load() (Config, error) {
	c := Config{
		KafkaBrokers:          strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaSecurityProtocol: strings.ToUpper(env("KAFKA_SECURITY_PROTOCOL", "PLAINTEXT")),
		KafkaSASLUsername:     env("KAFKA_SASL_USERNAME", ""),
		KafkaSASLPassword:     env("KAFKA_SASL_PASSWORD", ""),
		GroupID:               env("KAFKA_GROUP_ID", "carteiro-dispatcher"),
		TopicOutbound:         env("TOPIC_OUTBOUND", "email.outbound"),
		TopicDelivery:         env("TOPIC_DELIVERY", "email.delivery"),
		TopicBounce:           env("TOPIC_BOUNCE", "email.bounce"),
		TopicDLQ:              env("TOPIC_DLQ", "email.outbound.dlq"),
		MySQLDSN:              env("MYSQL_DSN", "carteiro:carteiro@tcp(localhost:3306)/dispatcher"),
		SMTPHost:              env("SMTP_HOST", "localhost"),
		SMTPUsername:          env("SMTP_USERNAME", ""),
		SMTPPassword:          env("SMTP_PASSWORD", ""),
		SMTPHelo:              env("SMTP_HELO", "dispatcher.carteiro.local"),
		MailFrom:              env("MAIL_FROM", "Carteiro <nao-responda@carteiro.local>"),
		BounceFrom:            env("BOUNCE_FROM", "bounces@carteiro.local"),
		MailDomain:            env("MAIL_DOMAIN", "carteiro.local"),
		HTTPAddr:              env("HTTP_ADDR", ":9102"),
		Version:               env("APP_VERSION", "dev"),
	}
	var err error
	if c.Workers, err = intEnv("WORKERS", 2); err != nil {
		return c, err
	}
	if c.SMTPPort, err = intEnv("SMTP_PORT", 25); err != nil {
		return c, err
	}
	if c.MaxAttempts, err = intEnv("MAX_ATTEMPTS", 5); err != nil {
		return c, err
	}
	if c.SMTPStartTLS, err = strconv.ParseBool(env("SMTP_STARTTLS", "false")); err != nil {
		return c, fmt.Errorf("SMTP_STARTTLS: %w", err)
	}
	if c.SMTPTimeout, err = time.ParseDuration(env("SMTP_TIMEOUT", "15s")); err != nil {
		return c, fmt.Errorf("SMTP_TIMEOUT: %w", err)
	}
	if c.RetryBase, err = time.ParseDuration(env("RETRY_BASE", "500ms")); err != nil {
		return c, fmt.Errorf("RETRY_BASE: %w", err)
	}
	if c.RetryMax, err = time.ParseDuration(env("RETRY_MAX", "30s")); err != nil {
		return c, fmt.Errorf("RETRY_MAX: %w", err)
	}
	if c.KafkaSecurityProtocol != "PLAINTEXT" && c.KafkaSecurityProtocol != "SASL_SSL" {
		return c, fmt.Errorf("KAFKA_SECURITY_PROTOCOL inválido: %q", c.KafkaSecurityProtocol)
	}
	if c.MaxAttempts < 1 || c.Workers < 1 {
		return c, fmt.Errorf("MAX_ATTEMPTS e WORKERS devem ser maiores que zero")
	}
	return c, nil
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func intEnv(key string, def int) (int, error) {
	v, err := strconv.Atoi(env(key, strconv.Itoa(def)))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return v, nil
}
