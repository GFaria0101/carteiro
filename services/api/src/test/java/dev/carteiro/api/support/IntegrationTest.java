package dev.carteiro.api.support;

import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.Properties;
import java.util.UUID;

import org.apache.kafka.clients.consumer.ConsumerConfig;
import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.apache.kafka.clients.consumer.KafkaConsumer;
import org.apache.kafka.common.serialization.StringDeserializer;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.context.annotation.Import;
import org.springframework.core.ParameterizedTypeReference;
import org.springframework.http.ResponseEntity;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.web.client.RestClient;
import org.testcontainers.kafka.KafkaContainer;

@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT,
        properties = "carteiro.outbox.poll-interval-ms=50")
@ActiveProfiles("local")
@Import(TestcontainersConfig.class)
public abstract class IntegrationTest {

    protected static final ParameterizedTypeReference<Map<String, Object>> JSON = new ParameterizedTypeReference<>() {
    };
    protected static final String LOJA_KEY = "loja-demo-key";
    protected static final String PROBE_KEY = "probe-demo-key";

    @LocalServerPort
    int port;

    @Autowired
    protected JdbcClient jdbc;

    @Autowired
    protected KafkaTemplate<String, String> kafka;

    @Autowired
    protected KafkaContainer kafkaContainer;

    protected RestClient client(String apiKey) {
        RestClient.Builder builder = RestClient.builder()
                .baseUrl("http://localhost:" + port)
                // Devolve 4xx/5xx como resposta em vez de exceção: os testes verificam o status
                .defaultStatusHandler(status -> true, (req, res) -> { });
        if (apiKey != null) {
            builder.defaultHeader("X-Api-Key", apiKey);
        }
        return builder.build();
    }

    protected ResponseEntity<Map<String, Object>> send(String apiKey, String idempotencyKey, Map<String, Object> body) {
        return client(apiKey).post().uri("/v1/messages")
                .header("Idempotency-Key", idempotencyKey)
                .body(body)
                .retrieve()
                .toEntity(JSON);
    }

    protected static Map<String, Object> email(String to) {
        return Map.of("to", to, "subject", "Seu pedido foi enviado", "text", "Olá! O pedido 123 saiu para entrega.");
    }

    protected static String newKey() {
        return "pedido-" + UUID.randomUUID();
    }

    protected ResponseEntity<Map<String, Object>> get(String apiKey, Object id) {
        return client(apiKey).get().uri("/v1/messages/{id}", id).retrieve().toEntity(JSON);
    }

    protected String status(Object id) {
        return jdbc.sql("select status from message where id = :id")
                .param("id", UUID.fromString(id.toString())).query(String.class).single();
    }

    /** Lê o tópico desde o início até achar os registros pedidos ou estourar o tempo. */
    protected List<ConsumerRecord<String, String>> readTopic(String topic, java.util.function.Predicate<ConsumerRecord<String, String>> filter,
                                                             int expected, Duration timeout) {
        Properties props = new Properties();
        props.put(ConsumerConfig.BOOTSTRAP_SERVERS_CONFIG, kafkaContainer.getBootstrapServers());
        props.put(ConsumerConfig.GROUP_ID_CONFIG, "test-" + UUID.randomUUID());
        props.put(ConsumerConfig.AUTO_OFFSET_RESET_CONFIG, "earliest");
        props.put(ConsumerConfig.KEY_DESERIALIZER_CLASS_CONFIG, StringDeserializer.class.getName());
        props.put(ConsumerConfig.VALUE_DESERIALIZER_CLASS_CONFIG, StringDeserializer.class.getName());
        List<ConsumerRecord<String, String>> found = new ArrayList<>();
        try (KafkaConsumer<String, String> consumer = new KafkaConsumer<>(props)) {
            consumer.subscribe(List.of(topic));
            long deadline = System.nanoTime() + timeout.toNanos();
            while (found.size() < expected && System.nanoTime() < deadline) {
                for (ConsumerRecord<String, String> record : consumer.poll(Duration.ofMillis(250))) {
                    if (filter.test(record)) {
                        found.add(record);
                    }
                }
            }
        }
        return found;
    }
}
