package dev.carteiro.api.delivery;

import static org.assertj.core.api.Assertions.assertThat;
import static org.awaitility.Awaitility.await;

import java.time.Duration;
import java.time.Instant;
import java.util.UUID;

import dev.carteiro.api.support.IntegrationTest;
import org.junit.jupiter.api.Test;

class DeliveryEventIT extends IntegrationTest {

    private static final Duration WAIT = Duration.ofSeconds(30);

    @Test
    void sentEventUpdatesTheMessage() {
        String id = accepted();

        publish(event(UUID.randomUUID(), id, "SENT", 250, 1));

        await().atMost(WAIT).until(() -> status(id).equals("SENT"));
        assertThat(jdbc.sql("select last_smtp_code from message where id = :id")
                .param("id", UUID.fromString(id)).query(Integer.class).single()).isEqualTo(250);
    }

    @Test
    void redeliveredEventIsAppliedOnce() {
        String id = accepted();
        String event = event(UUID.randomUUID(), id, "SENT", 250, 1);

        publish(event);
        publish(event);
        // Marcador: quando este evento posterior for aplicado, os anteriores já foram consumidos
        publish(event(UUID.randomUUID(), id, "BOUNCED", 550, 1));

        await().atMost(WAIT).until(() -> status(id).equals("BOUNCED"));
        assertThat(history(id, "SENT")).isEqualTo(1);
    }

    @Test
    void lateSendResultDoesNotUndoABounce() {
        String id = accepted();

        publish(event(UUID.randomUUID(), id, "BOUNCED", 550, 1));
        await().atMost(WAIT).until(() -> status(id).equals("BOUNCED"));
        publish(event(UUID.randomUUID(), id, "SENT", 250, 1));
        String marker = accepted();
        publish(event(UUID.randomUUID(), marker, "SENT", 250, 1));
        await().atMost(WAIT).until(() -> status(marker).equals("SENT"));

        assertThat(status(id)).isEqualTo("BOUNCED");
    }

    @Test
    void unreadableEventGoesToTheDeadLetterTopicWithoutBlockingTheNextOnes() {
        String id = accepted();

        kafka.send("email.delivery", id, "{isto não é json");
        publish(event(UUID.randomUUID(), id, "SUPPRESSED", null, 0));

        await().atMost(WAIT).until(() -> status(id).equals("SUPPRESSED"));
        assertThat(readTopic("email.delivery.dlq", r -> id.equals(r.key()), 1, WAIT)).hasSize(1);
    }

    private String accepted() {
        return (String) send(LOJA_KEY, newKey(), email("ines@exemplo.test")).getBody().get("id");
    }

    private void publish(String json) {
        String messageId = json.replaceAll(".*\"messageId\":\"([^\"]+)\".*", "$1");
        kafka.send("email.delivery", messageId, json).join();
    }

    private static String event(UUID eventId, String messageId, String status, Integer code, int attempts) {
        return """
                {"eventId":"%s","messageId":"%s","status":"%s","smtpCode":%s,"attempts":%d,\
                "detail":"teste","occurredAt":"%s"}""".formatted(eventId, messageId, status, code, attempts, Instant.now());
    }

    private long history(String id, String status) {
        return jdbc.sql("select count(*) from message_event where message_id = :id and status = :status")
                .param("id", UUID.fromString(id)).param("status", status).query(Long.class).single();
    }
}
