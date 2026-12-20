package dev.carteiro.api.message;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.util.Collection;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;

@Repository
public class MessageRepository {

    private static final String COLUMNS = """
            id, client_id, request_hash, status, recipient, subject, attempts, last_smtp_code, created_at, updated_at""";

    private final JdbcClient jdbc;

    MessageRepository(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    /** Insere se a chave de idempotência ainda não foi usada por este cliente. */
    boolean insertIfAbsent(UUID id, UUID clientId, String idempotencyKey, String requestHash,
                           SendMessageRequest request, Instant now) {
        return jdbc.sql("""
                        insert into message (id, client_id, idempotency_key, request_hash, recipient, subject, body,
                                             status, created_at, updated_at)
                        values (:id, :client, :key, :hash, :to, :subject, :body, 'QUEUED', :now, :now)
                        on conflict (client_id, idempotency_key) do nothing""")
                .param("id", id)
                .param("client", clientId)
                .param("key", idempotencyKey)
                .param("hash", requestHash)
                .param("to", request.to().trim())
                .param("subject", request.subject())
                .param("body", request.text())
                .param("now", OffsetDateTime.ofInstant(now, ZoneOffset.UTC))
                .update() == 1;
    }

    Optional<StoredMessage> findByIdempotencyKey(UUID clientId, String key) {
        return jdbc.sql("select " + COLUMNS + " from message where client_id = :client and idempotency_key = :key")
                .param("client", clientId)
                .param("key", key)
                .query(MessageRepository::map)
                .optional();
    }

    Optional<StoredMessage> findById(UUID id) {
        return jdbc.sql("select " + COLUMNS + " from message where id = :id")
                .param("id", id)
                .query(MessageRepository::map)
                .optional();
    }

    List<MessageView.Event> events(UUID messageId) {
        return jdbc.sql("select status, detail, occurred_at from message_event where message_id = :id order by id")
                .param("id", messageId)
                .query((rs, n) -> new MessageView.Event(MessageStatus.valueOf(rs.getString("status")),
                        rs.getString("detail"), rs.getObject("occurred_at", OffsetDateTime.class)))
                .list();
    }

    public void addEvent(UUID messageId, MessageStatus status, String detail, Instant at) {
        jdbc.sql("insert into message_event (message_id, status, detail, occurred_at) values (:id, :status, :detail, :at)")
                .param("id", messageId)
                .param("status", status.name())
                .param("detail", detail)
                .param("at", OffsetDateTime.ofInstant(at, ZoneOffset.UTC))
                .update();
    }

    /** Muda o estado somente se o atual estiver entre os permitidos. Devolve se houve mudança. */
    public boolean transition(UUID id, Collection<MessageStatus> from, MessageStatus to, Integer smtpCode,
                              int attempts, Instant now) {
        return jdbc.sql("""
                        update message
                           set status = :to, last_smtp_code = coalesce(:code, last_smtp_code),
                               attempts = greatest(attempts, :attempts), updated_at = :now
                         where id = :id and status in (:from)""")
                .param("to", to.name())
                .param("code", smtpCode, java.sql.Types.INTEGER)
                .param("attempts", attempts)
                .param("now", OffsetDateTime.ofInstant(now, ZoneOffset.UTC))
                .param("id", id)
                .param("from", from.stream().map(Enum::name).toList())
                .update() == 1;
    }

    public Optional<OffsetDateTime> createdAt(UUID id) {
        return jdbc.sql("select created_at from message where id = :id")
                .param("id", id)
                .query(OffsetDateTime.class)
                .optional();
    }

    private static StoredMessage map(ResultSet rs, int n) throws SQLException {
        UUID id = rs.getObject("id", UUID.class);
        int code = rs.getInt("last_smtp_code");
        Integer lastCode = rs.wasNull() ? null : code;
        OffsetDateTime created = rs.getObject("created_at", OffsetDateTime.class);
        MessageView view = new MessageView(id, MessageStatus.valueOf(rs.getString("status")), rs.getString("recipient"),
                rs.getString("subject"), rs.getInt("attempts"), lastCode, created,
                rs.getObject("updated_at", OffsetDateTime.class), List.of());
        return new StoredMessage(id, rs.getObject("client_id", UUID.class), rs.getString("request_hash"), view, created);
    }
}
