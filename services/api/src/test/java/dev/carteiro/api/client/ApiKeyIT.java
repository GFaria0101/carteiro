package dev.carteiro.api.client;

import static org.assertj.core.api.Assertions.assertThat;

import java.util.Map;

import dev.carteiro.api.support.IntegrationTest;
import org.junit.jupiter.api.Test;
import org.springframework.http.ResponseEntity;

class ApiKeyIT extends IntegrationTest {

    @Test
    void requestWithoutKeyIsRejected() {
        ResponseEntity<Map<String, Object>> response = send(null, newKey(), email("ana@exemplo.test"));

        assertThat(response.getStatusCode().value()).isEqualTo(401);
        assertThat(response.getBody()).containsEntry("code", "INVALID_API_KEY");
    }

    @Test
    void requestWithUnknownKeyIsRejected() {
        ResponseEntity<Map<String, Object>> response = send("chave-que-nao-existe", newKey(), email("ana@exemplo.test"));

        assertThat(response.getStatusCode().value()).isEqualTo(401);
    }

    @Test
    void healthIsPublic() {
        ResponseEntity<Map<String, Object>> response = client(null).get().uri("/actuator/health/readiness")
                .retrieve().toEntity(JSON);

        assertThat(response.getStatusCode().value()).isEqualTo(200);
    }

    @Test
    void keysAreStoredOnlyAsHashes() {
        long plain = jdbc.sql("select count(*) from api_client where key_hash = :key")
                .param("key", LOJA_KEY).query(Long.class).single();

        assertThat(plain).isZero();
    }
}
