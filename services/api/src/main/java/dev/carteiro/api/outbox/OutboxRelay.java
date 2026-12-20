package dev.carteiro.api.outbox;

import java.nio.charset.StandardCharsets;
import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.TimeUnit;

import dev.carteiro.api.shared.CarteiroProperties;
import io.micrometer.core.instrument.Counter;
import io.micrometer.core.instrument.Gauge;
import io.micrometer.core.instrument.MeterRegistry;
import org.apache.kafka.clients.producer.ProducerRecord;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.kafka.support.SendResult;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Publica a outbox no Kafka. Um registro só é marcado como publicado depois do ack do broker
 * (acks=all); se o envio falhar, a transação desfaz a marcação e o lote volta na próxima rodada.
 * Entrega pelo menos uma vez: o dispatcher deduplica pelo messageId.
 */
@Component
class OutboxRelay {

    private static final Logger log = LoggerFactory.getLogger(OutboxRelay.class);
    private static final Duration MAX_BACKOFF = Duration.ofSeconds(30);

    private final OutboxRepository outbox;
    private final KafkaTemplate<String, String> kafka;
    private final TransactionTemplate tx;
    private final CarteiroProperties properties;
    private final Clock clock;
    private final Counter published;
    private final Counter failures;

    private int consecutiveFailures;
    private Instant nextAttempt = Instant.MIN;

    OutboxRelay(OutboxRepository outbox, KafkaTemplate<String, String> kafka, TransactionTemplate tx,
                CarteiroProperties properties, Clock clock, MeterRegistry meters) {
        this.outbox = outbox;
        this.kafka = kafka;
        this.tx = tx;
        this.properties = properties;
        this.clock = clock;
        this.published = meters.counter("carteiro.outbox.published");
        this.failures = meters.counter("carteiro.outbox.publish.failures");
        Gauge.builder("carteiro.outbox.pending", outbox, OutboxRepository::countPending)
                .description("Eventos ainda não confirmados pelo Kafka")
                .register(meters);
    }

    @Scheduled(fixedDelayString = "${carteiro.outbox.poll-interval-ms:200}")
    void publishPending() {
        if (clock.instant().isBefore(nextAttempt)) {
            return;
        }
        try {
            int batch = properties.outbox().batchSize();
            Integer sent;
            // Esvazia o acúmulo no mesmo ciclo enquanto os lotes vierem cheios
            do {
                sent = tx.execute(status -> publishBatch(batch));
            } while (sent != null && sent == batch);
            consecutiveFailures = 0;
        } catch (RuntimeException e) {
            failures.increment();
            consecutiveFailures++;
            Duration wait = backoff(consecutiveFailures);
            nextAttempt = clock.instant().plus(wait);
            log.warn("Falha ao publicar a outbox ({} seguidas); nova tentativa em {} ms: {}",
                    consecutiveFailures, wait.toMillis(), e.toString());
        }
    }

    static Duration backoff(int failures) {
        long millis = 500L << Math.min(failures - 1, 10);
        return Duration.ofMillis(Math.min(millis, MAX_BACKOFF.toMillis()));
    }

    private int publishBatch(int limit) {
        List<OutboxRepository.Pending> pending = outbox.lockBatch(limit);
        if (pending.isEmpty()) {
            return 0;
        }
        List<CompletableFuture<SendResult<String, String>>> sends = new ArrayList<>(pending.size());
        for (OutboxRepository.Pending p : pending) {
            ProducerRecord<String, String> record = new ProducerRecord<>(p.topic(), p.key(), p.payload());
            record.headers().add("event-id", p.eventId().getBytes(StandardCharsets.UTF_8));
            record.headers().add("event-type", p.type().getBytes(StandardCharsets.UTF_8));
            sends.add(kafka.send(record));
        }
        try {
            CompletableFuture.allOf(sends.toArray(CompletableFuture[]::new)).get(20, TimeUnit.SECONDS);
        } catch (Exception e) {
            if (e instanceof InterruptedException) {
                Thread.currentThread().interrupt();
            }
            throw new IllegalStateException("Kafka não confirmou o lote da outbox", e);
        }
        outbox.markPublished(pending.stream().map(OutboxRepository.Pending::id).toList());
        published.increment(pending.size());
        return pending.size();
    }
}
