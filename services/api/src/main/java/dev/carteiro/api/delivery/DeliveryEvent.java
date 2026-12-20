package dev.carteiro.api.delivery;

import java.time.Instant;
import java.util.UUID;

import com.fasterxml.jackson.annotation.JsonIgnoreProperties;

/** Resultado publicado pelo dispatcher em email.delivery. Contrato em docs/eventos.md. */
@JsonIgnoreProperties(ignoreUnknown = true)
public record DeliveryEvent(
        UUID eventId,
        UUID messageId,
        String status,
        Integer smtpCode,
        int attempts,
        String detail,
        Instant occurredAt) {
}
