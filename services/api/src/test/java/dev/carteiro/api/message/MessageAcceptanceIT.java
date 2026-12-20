package dev.carteiro.api.message;

import static org.assertj.core.api.Assertions.assertThat;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;

import dev.carteiro.api.support.IntegrationTest;
import org.junit.jupiter.api.Test;
import org.springframework.http.ResponseEntity;

class MessageAcceptanceIT extends IntegrationTest {

    @Test
    void acceptsMessageAndWritesOutboxInTheSameTransaction() {
        ResponseEntity<Map<String, Object>> response = send(LOJA_KEY, newKey(), email("ana@exemplo.test"));

        assertThat(response.getStatusCode().value()).isEqualTo(202);
        assertThat(response.getHeaders().getLocation()).isNotNull();
        assertThat(response.getBody()).containsEntry("status", "QUEUED").containsEntry("to", "ana@exemplo.test");
        UUID id = UUID.fromString((String) response.getBody().get("id"));
        long outbox = jdbc.sql("select count(*) from outbox where message_key = :id")
                .param("id", id.toString()).query(Long.class).single();
        assertThat(outbox).isEqualTo(1);
        assertThat((List<?>) response.getBody().get("events")).hasSize(1);
    }

    @Test
    void repeatingTheRequestReturnsTheOriginalMessage() {
        String key = newKey();

        ResponseEntity<Map<String, Object>> first = send(LOJA_KEY, key, email("bia@exemplo.test"));
        ResponseEntity<Map<String, Object>> second = send(LOJA_KEY, key, email("bia@exemplo.test"));

        assertThat(first.getStatusCode().value()).isEqualTo(202);
        assertThat(second.getStatusCode().value()).isEqualTo(200);
        assertThat(second.getHeaders().getFirst("Idempotent-Replayed")).isEqualTo("true");
        assertThat(second.getBody().get("id")).isEqualTo(first.getBody().get("id"));
        assertThat(messagesWithKey(key)).isEqualTo(1);
    }

    @Test
    void reusingAKeyWithOtherContentIsRejected() {
        String key = newKey();
        send(LOJA_KEY, key, email("caio@exemplo.test"));

        ResponseEntity<Map<String, Object>> response = send(LOJA_KEY, key, email("outra@exemplo.test"));

        assertThat(response.getStatusCode().value()).isEqualTo(422);
        assertThat(response.getBody()).containsEntry("code", "IDEMPOTENCY_KEY_REUSED");
    }

    @Test
    void theSameKeyFromAnotherClientIsAnotherMessage() {
        String key = newKey();

        Object fromLoja = send(LOJA_KEY, key, email("duda@exemplo.test")).getBody().get("id");
        Object fromProbe = send(PROBE_KEY, key, email("duda@exemplo.test")).getBody().get("id");

        assertThat(fromProbe).isNotEqualTo(fromLoja);
    }

    @Test
    void concurrentRequestsWithTheSameKeyCreateOneMessage() throws Exception {
        String key = newKey();
        int requests = 20;
        CountDownLatch start = new CountDownLatch(1);
        List<Future<ResponseEntity<Map<String, Object>>>> futures = new ArrayList<>();

        try (ExecutorService pool = Executors.newFixedThreadPool(requests)) {
            for (int i = 0; i < requests; i++) {
                futures.add(pool.submit(() -> {
                    start.await();
                    return send(LOJA_KEY, key, email("edu@exemplo.test"));
                }));
            }
            start.countDown();
            List<Object> ids = new ArrayList<>();
            for (Future<ResponseEntity<Map<String, Object>>> f : futures) {
                ResponseEntity<Map<String, Object>> r = f.get();
                assertThat(r.getStatusCode().value()).isIn(200, 202);
                ids.add(r.getBody().get("id"));
            }
            assertThat(ids).containsOnly(ids.getFirst());
        }
        assertThat(messagesWithKey(key)).isEqualTo(1);
        long outbox = jdbc.sql("""
                        select count(*) from outbox o join message m on o.message_key = m.id::text
                         where m.idempotency_key = :key""")
                .param("key", key).query(Long.class).single();
        assertThat(outbox).isEqualTo(1);
    }

    @Test
    void lineBreakInSubjectIsRejectedToPreventHeaderInjection() {
        Map<String, Object> body = Map.of("to", "fabi@exemplo.test",
                "subject", "Oi\r\nBcc: todos@exemplo.test", "text", "corpo");

        assertThat(send(LOJA_KEY, newKey(), body).getStatusCode().value()).isEqualTo(400);
    }

    @Test
    void invalidRecipientIsRejected() {
        assertThat(send(LOJA_KEY, newKey(), email("nao-e-um-email")).getStatusCode().value()).isEqualTo(400);
    }

    @Test
    void anotherClientsMessageLooksLikeItDoesNotExist() {
        Object id = send(LOJA_KEY, newKey(), email("gabi@exemplo.test")).getBody().get("id");

        assertThat(get(LOJA_KEY, id).getStatusCode().value()).isEqualTo(200);
        assertThat(get(PROBE_KEY, id).getStatusCode().value()).isEqualTo(404);
    }

    private long messagesWithKey(String key) {
        return jdbc.sql("select count(*) from message where idempotency_key = :key")
                .param("key", key).query(Long.class).single();
    }
}
