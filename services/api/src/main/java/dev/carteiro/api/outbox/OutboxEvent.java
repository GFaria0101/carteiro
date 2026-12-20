package dev.carteiro.api.outbox;

import java.util.UUID;

public interface OutboxEvent {

    UUID eventId();
}
