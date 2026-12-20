package dev.carteiro.api.shared;

import org.springframework.boot.context.properties.ConfigurationProperties;

@ConfigurationProperties("carteiro")
public record CarteiroProperties(Topics topics, Outbox outbox) {

    public record Topics(String outbound, String delivery) {
    }

    public record Outbox(long pollIntervalMs, int batchSize) {
    }
}
