package dev.carteiro.api.outbox;

import java.util.List;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.json.JsonMapper;

@Repository
public class OutboxRepository {

    private final JdbcClient jdbc;
    private final JsonMapper json;

    OutboxRepository(JdbcClient jdbc, JsonMapper json) {
        this.jdbc = jdbc;
        this.json = json;
    }

    record Pending(long id, String eventId, String topic, String key, String type, String payload) {
    }

    /** Deve ser chamado dentro da transação que alterou o estado de negócio. */
    public void enqueue(String topic, String key, String type, OutboxEvent event) {
        jdbc.sql("""
                        insert into outbox (event_id, topic, message_key, event_type, payload)
                        values (:eventId, :topic, :key, :type, cast(:payload as jsonb))""")
                .param("eventId", event.eventId())
                .param("topic", topic)
                .param("key", key)
                .param("type", type)
                .param("payload", json.writeValueAsString(event))
                .update();
    }

    /** Trava o lote: outra réplica da API pega os próximos registros em vez de esperar. */
    List<Pending> lockBatch(int limit) {
        return jdbc.sql("""
                        select id, event_id, topic, message_key, event_type, payload::text as payload
                          from outbox where published_at is null
                         order by id limit :limit
                           for update skip locked""")
                .param("limit", limit)
                .query((rs, n) -> new Pending(rs.getLong("id"), rs.getString("event_id"), rs.getString("topic"),
                        rs.getString("message_key"), rs.getString("event_type"), rs.getString("payload")))
                .list();
    }

    void markPublished(List<Long> ids) {
        jdbc.sql("update outbox set published_at = now() where id in (:ids)").param("ids", ids).update();
    }

    public long countPending() {
        return jdbc.sql("select count(*) from outbox where published_at is null").query(Long.class).single();
    }
}
