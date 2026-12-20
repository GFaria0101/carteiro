package dev.carteiro.api.outbox;

import java.time.Instant;
import java.util.UUID;

/** Evento publicado em email.outbound e consumido pelo dispatcher (Go). Contrato em docs/eventos.md. */
public record OutboundEmail(
        UUID eventId,
        UUID messageId,
        String client,
        String to,
        String subject,
        String text,
        Instant requestedAt) implements OutboxEvent {
}
