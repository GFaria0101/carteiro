"""Configuração por variáveis de ambiente."""

from __future__ import annotations

import os
from dataclasses import dataclass, field


def _env(key: str, default: str) -> str:
    value = os.environ.get(key, "")
    return value if value else default


def _bool(key: str, default: bool) -> bool:
    return _env(key, str(default)).strip().lower() in {"1", "true", "yes", "sim"}


@dataclass(frozen=True)
class Mailbox:
    """Credenciais de uma caixa acessada por IMAP e POP3."""

    user: str
    password: str


@dataclass(frozen=True)
class Config:
    api_url: str = field(default_factory=lambda: _env("API_URL", "http://localhost:8080"))
    api_key: str = field(default_factory=lambda: _env("PROBE_API_KEY", "probe-demo-key"))

    mail_host: str = field(default_factory=lambda: _env("MAIL_HOST", "localhost"))
    imap_port: int = field(default_factory=lambda: int(_env("IMAP_PORT", "3143")))
    pop3_port: int = field(default_factory=lambda: int(_env("POP3_PORT", "3110")))
    smtp_port: int = field(default_factory=lambda: int(_env("SMTP_PORT", "3025")))
    mail_tls: bool = field(default_factory=lambda: _bool("MAIL_TLS", False))
    mail_timeout: float = field(default_factory=lambda: float(_env("MAIL_TIMEOUT", "10")))

    probe_mailbox: Mailbox = field(
        default_factory=lambda: Mailbox(
            _env("PROBE_MAILBOX", "canary@carteiro.local"), _env("PROBE_MAILBOX_PASSWORD", "canary")
        )
    )
    bounce_mailbox: Mailbox = field(
        default_factory=lambda: Mailbox(
            _env("BOUNCE_MAILBOX", "bounces@carteiro.local"), _env("BOUNCE_MAILBOX_PASSWORD", "bounces")
        )
    )

    probe_interval: float = field(default_factory=lambda: float(_env("PROBE_INTERVAL", "30")))
    probe_timeout: float = field(default_factory=lambda: float(_env("PROBE_TIMEOUT", "60")))
    bounce_interval: float = field(default_factory=lambda: float(_env("BOUNCE_INTERVAL", "15")))

    kafka_brokers: str = field(default_factory=lambda: _env("KAFKA_BROKERS", "localhost:9092"))
    kafka_security_protocol: str = field(default_factory=lambda: _env("KAFKA_SECURITY_PROTOCOL", "PLAINTEXT"))
    kafka_sasl_username: str = field(default_factory=lambda: _env("KAFKA_SASL_USERNAME", ""))
    kafka_sasl_password: str = field(default_factory=lambda: _env("KAFKA_SASL_PASSWORD", ""))
    topic_bounce: str = field(default_factory=lambda: _env("TOPIC_BOUNCE", "email.bounce"))

    metrics_port: int = field(default_factory=lambda: int(_env("METRICS_PORT", "9103")))
    version: str = field(default_factory=lambda: _env("APP_VERSION", "dev"))

    def kafka_config(self) -> dict[str, str]:
        conf = {
            "bootstrap.servers": self.kafka_brokers,
            "acks": "all",
            "enable.idempotence": _env("KAFKA_ENABLE_IDEMPOTENCE", "true"),
            "client.id": "carteiro-mailbox-worker",
        }
        if self.kafka_security_protocol.upper() == "SASL_SSL":
            # Endpoint Kafka do Azure Event Hubs: usuário "$ConnectionString" e senha = connection string
            conf.update(
                {
                    "security.protocol": "SASL_SSL",
                    "sasl.mechanisms": "PLAIN",
                    "sasl.username": self.kafka_sasl_username,
                    "sasl.password": self.kafka_sasl_password,
                }
            )
        return conf
