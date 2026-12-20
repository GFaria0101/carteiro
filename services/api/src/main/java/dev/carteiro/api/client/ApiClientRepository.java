package dev.carteiro.api.client;

import java.util.Optional;
import java.util.UUID;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;

@Repository
public class ApiClientRepository {

    private final JdbcClient jdbc;

    ApiClientRepository(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    public Optional<ApiClient> findActiveByKey(String rawKey) {
        return jdbc.sql("select id, name from api_client where key_hash = :hash and active")
                .param("hash", ApiKeys.sha256(rawKey))
                .query((rs, n) -> new ApiClient(rs.getObject("id", UUID.class), rs.getString("name")))
                .optional();
    }
}
