package dev.carteiro.api.message;

import java.time.OffsetDateTime;
import java.util.List;
import java.util.UUID;

public record MessageView(
        UUID id,
        MessageStatus status,
        String to,
        String subject,
        int attempts,
        Integer lastSmtpCode,
        OffsetDateTime createdAt,
        OffsetDateTime updatedAt,
        List<Event> events) {

    public record Event(MessageStatus status, String detail, OffsetDateTime at) {
    }

    MessageView withEvents(List<Event> events) {
        return new MessageView(id, status, to, subject, attempts, lastSmtpCode, createdAt, updatedAt, events);
    }
}
