"""Lê DSNs da caixa de bounces via IMAP e publica cada falha em email.bounce."""

from __future__ import annotations

import json
import logging
from collections.abc import Callable
from datetime import UTC, datetime

from . import dsn, metrics

log = logging.getLogger("bounces")

Publish = Callable[[list[tuple[str, bytes]]], None]


class BounceProcessor:
    def __init__(
        self,
        fetch_unseen: Callable[[], list[tuple[bytes, bytes]]],
        mark_seen: Callable[[list[bytes]], None],
        publish: Publish,
    ) -> None:
        self.fetch_unseen = fetch_unseen
        self.mark_seen = mark_seen
        self.publish = publish

    def run_once(self) -> int:
        """Processa as mensagens não lidas. Só marca como lida depois do ack do Kafka."""
        published = 0
        for uid, raw in self.fetch_unseen():
            bounces = dsn.parse(raw)
            if not bounces:
                # Resposta humana, auto-reply ou DSN de atraso: não é falha de entrega
                metrics.BOUNCES_READ.labels("ignored").inc()
                self.mark_seen([uid])
                continue
            metrics.BOUNCES_READ.labels("dsn").inc()
            now = datetime.now(UTC).isoformat()
            records = [
                (
                    b.message_id or b.recipient,
                    json.dumps(
                        {
                            "eventId": b.event_id,
                            "messageId": b.message_id,
                            "recipient": b.recipient,
                            "status": b.status,
                            "diagnostic": b.diagnostic,
                            "receivedAt": now,
                        }
                    ).encode(),
                )
                for b in bounces
            ]
            self.publish(records)
            self.mark_seen([uid])
            published += len(records)
            metrics.BOUNCES_PUBLISHED.inc(len(records))
            for b in bounces:
                log.info(
                    "bounce publicado",
                    extra={
                        "carteiro.message_id": b.message_id,
                        "dsn.status": b.status,
                        "bounce.permanent": b.permanent,
                    },
                )
        return published


def kafka_publisher(conf: dict[str, str], topic: str) -> Publish:
    from confluent_kafka import Producer

    producer = Producer(conf)

    def publish(records: list[tuple[str, bytes]]) -> None:
        errors: list[str] = []

        def on_delivery(err, _msg) -> None:
            if err is not None:
                errors.append(str(err))

        for key, value in records:
            producer.produce(topic, key=key.encode(), value=value, on_delivery=on_delivery)
        remaining = producer.flush(15)
        if remaining or errors:
            raise RuntimeError(f"Kafka não confirmou {remaining} registro(s): {errors}")

    return publish
