package dev.carteiro.api.outbox;

import static org.assertj.core.api.Assertions.assertThat;
import static org.awaitility.Awaitility.await;

import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.List;

import dev.carteiro.api.support.IntegrationTest;
import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

class OutboxPublishIT extends IntegrationTest {

    @Autowired
    JsonMapper json;

    @Test
    void acceptedMessageIsPublishedToKafkaKeyedByMessageId() {
        String id = (String) send(LOJA_KEY, newKey(), email("hugo@exemplo.test")).getBody().get("id");

        List<ConsumerRecord<String, String>> records = readTopic("email.outbound", r -> id.equals(r.key()), 1,
                Duration.ofSeconds(30));

        assertThat(records).hasSize(1);
        ConsumerRecord<String, String> record = records.getFirst();
        JsonNode payload = json.readTree(record.value());
        assertThat(payload.get("messageId").asString()).isEqualTo(id);
        assertThat(payload.get("to").asString()).isEqualTo("hugo@exemplo.test");
        assertThat(payload.hasNonNull("eventId")).isTrue();
        assertThat(new String(record.headers().lastHeader("event-type").value(), StandardCharsets.UTF_8))
                .isEqualTo("email.requested");
        await().atMost(Duration.ofSeconds(10)).until(() -> jdbc.sql(
                        "select published_at is not null from outbox where message_key = :id")
                .param("id", id).query(Boolean.class).single());
    }
}
