package dev.carteiro.api.message;

import java.time.Clock;
import java.time.Instant;
import java.util.UUID;

import dev.carteiro.api.client.ApiClient;
import dev.carteiro.api.outbox.OutboundEmail;
import dev.carteiro.api.outbox.OutboxRepository;
import dev.carteiro.api.shared.ApiException;
import dev.carteiro.api.shared.CarteiroProperties;
import io.micrometer.core.instrument.MeterRegistry;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class MessageService {

    private static final Logger log = LoggerFactory.getLogger(MessageService.class);

    private final MessageRepository messages;
    private final OutboxRepository outbox;
    private final CarteiroProperties properties;
    private final MeterRegistry meters;
    private final Clock clock;

    MessageService(MessageRepository messages, OutboxRepository outbox, CarteiroProperties properties,
                   MeterRegistry meters, Clock clock) {
        this.messages = messages;
        this.outbox = outbox;
        this.properties = properties;
        this.meters = meters;
        this.clock = clock;
    }

    public record Accepted(MessageView message, boolean replayed) {
    }

    /**
     * Aceita a mensagem e grava o evento de saída na mesma transação (outbox). Repetir o pedido com a
     * mesma chave devolve a mensagem original; reutilizar a chave com outro conteúdo é um erro.
     */
    @Transactional
    public Accepted accept(ApiClient client, String idempotencyKey, SendMessageRequest request) {
        String hash = RequestHash.of(request);
        UUID id = UUID.randomUUID();
        Instant now = clock.instant();

        if (!messages.insertIfAbsent(id, client.id(), idempotencyKey, hash, request, now)) {
            StoredMessage existing = messages.findByIdempotencyKey(client.id(), idempotencyKey).orElseThrow();
            if (!existing.requestHash().equals(hash)) {
                throw ApiException.unprocessable("IDEMPOTENCY_KEY_REUSED",
                        "A chave de idempotência já foi usada com outro conteúdo");
            }
            meters.counter("carteiro.messages.replayed", "client", client.name()).increment();
            log.atInfo().addKeyValue("carteiro.message_id", existing.id()).addKeyValue("carteiro.client", client.name())
                    .log("Pedido repetido com a mesma chave de idempotência; devolvendo a mensagem original");
            return new Accepted(withEvents(existing), true);
        }

        messages.addEvent(id, MessageStatus.QUEUED, "Aceita pela API", now);
        outbox.enqueue(properties.topics().outbound(), id.toString(), "email.requested",
                new OutboundEmail(UUID.randomUUID(), id, client.name(), request.to().trim(), request.subject(),
                        request.text(), now));
        meters.counter("carteiro.messages.accepted", "client", client.name()).increment();
        log.atInfo().addKeyValue("carteiro.message_id", id).addKeyValue("carteiro.client", client.name())
                .log("Mensagem aceita e gravada na outbox");
        return new Accepted(find(client, id), false);
    }

    @Transactional(readOnly = true)
    public MessageView find(ApiClient client, UUID id) {
        StoredMessage stored = messages.findById(id)
                // Mensagem de outro cliente responde como inexistente: não revela que o id existe
                .filter(m -> m.clientId().equals(client.id()))
                .orElseThrow(() -> ApiException.notFound("Mensagem", id));
        return withEvents(stored);
    }

    private MessageView withEvents(StoredMessage stored) {
        return stored.view().withEvents(messages.events(stored.id()));
    }
}
