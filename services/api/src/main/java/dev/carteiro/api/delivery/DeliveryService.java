package dev.carteiro.api.delivery;

import java.time.Clock;
import java.time.Duration;
import java.time.Instant;

import dev.carteiro.api.message.MessageRepository;
import dev.carteiro.api.message.MessageStatus;
import io.micrometer.core.instrument.MeterRegistry;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class DeliveryService {

    private static final Logger log = LoggerFactory.getLogger(DeliveryService.class);

    private final JdbcClient jdbc;
    private final MessageRepository messages;
    private final MeterRegistry meters;
    private final Clock clock;

    DeliveryService(JdbcClient jdbc, MessageRepository messages, MeterRegistry meters, Clock clock) {
        this.jdbc = jdbc;
        this.messages = messages;
        this.meters = meters;
        this.clock = clock;
    }

    public enum Outcome { APPLIED, DUPLICATE, IGNORED }

    /**
     * Aplica um resultado de entrega uma única vez. O eventId deduplica reentregas do Kafka; a
     * transição condicionada ao estado atual descarta resultados que chegam tarde.
     */
    @Transactional
    public Outcome apply(DeliveryEvent event) {
        MessageStatus target = MessageStatus.valueOf(event.status());
        if (target == MessageStatus.QUEUED) {
            throw new IllegalArgumentException("Evento de entrega com estado inválido: " + event.status());
        }
        int inserted = jdbc.sql("insert into processed_event (event_id) values (:id) on conflict do nothing")
                .param("id", event.eventId())
                .update();
        if (inserted == 0) {
            meters.counter("carteiro.delivery.events", "outcome", "duplicate").increment();
            return Outcome.DUPLICATE;
        }

        Instant now = clock.instant();
        boolean changed = messages.transition(event.messageId(), target.allowedFrom(), target, event.smtpCode(),
                event.attempts(), now);
        if (!changed) {
            log.atInfo().addKeyValue("carteiro.message_id", event.messageId()).addKeyValue("carteiro.status", target)
                    .log("Resultado {} ignorado: o estado atual da mensagem não permite a transição", target);
            meters.counter("carteiro.delivery.events", "outcome", "ignored").increment();
            return Outcome.IGNORED;
        }

        messages.addEvent(event.messageId(), target, event.detail(), event.occurredAt() != null ? event.occurredAt() : now);
        log.atInfo().addKeyValue("carteiro.message_id", event.messageId()).addKeyValue("carteiro.status", target)
                .log("Estado da mensagem atualizado para {}", target);
        meters.counter("carteiro.delivery.events", "outcome", "applied", "status", target.name()).increment();
        if (target == MessageStatus.SENT) {
            messages.createdAt(event.messageId()).ifPresent(created ->
                    meters.timer("carteiro.delivery.latency")
                            .record(Duration.between(created.toInstant(), event.occurredAt() != null ? event.occurredAt() : now)));
        }
        return Outcome.APPLIED;
    }
}
