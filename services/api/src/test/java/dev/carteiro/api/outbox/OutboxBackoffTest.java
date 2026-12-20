package dev.carteiro.api.outbox;

import static org.assertj.core.api.Assertions.assertThat;

import java.time.Duration;

import org.junit.jupiter.api.Test;

class OutboxBackoffTest {

    @Test
    void doublesUntilTheCap() {
        assertThat(OutboxRelay.backoff(1)).isEqualTo(Duration.ofMillis(500));
        assertThat(OutboxRelay.backoff(2)).isEqualTo(Duration.ofSeconds(1));
        assertThat(OutboxRelay.backoff(4)).isEqualTo(Duration.ofSeconds(4));
        assertThat(OutboxRelay.backoff(7)).isEqualTo(Duration.ofSeconds(30));
        assertThat(OutboxRelay.backoff(100)).isEqualTo(Duration.ofSeconds(30));
    }
}
