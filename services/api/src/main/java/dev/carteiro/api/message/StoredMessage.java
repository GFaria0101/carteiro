package dev.carteiro.api.message;

import java.time.OffsetDateTime;
import java.util.UUID;

record StoredMessage(UUID id, UUID clientId, String requestHash, MessageView view, OffsetDateTime createdAt) {
}
