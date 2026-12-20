package dev.carteiro.api.message;

import static org.assertj.core.api.Assertions.assertThat;

import org.junit.jupiter.api.Test;

class MessageStatusTest {

    @Test
    void finalResultsOnlyLeaveTheQueue() {
        assertThat(MessageStatus.SENT.allowedFrom()).containsExactly(MessageStatus.QUEUED);
        assertThat(MessageStatus.FAILED.allowedFrom()).containsExactly(MessageStatus.QUEUED);
        assertThat(MessageStatus.SUPPRESSED.allowedFrom()).containsExactly(MessageStatus.QUEUED);
    }

    @Test
    void bounceMayArriveAfterSend() {
        assertThat(MessageStatus.BOUNCED.allowedFrom()).contains(MessageStatus.SENT, MessageStatus.QUEUED);
        assertThat(MessageStatus.SENT.allowedFrom()).doesNotContain(MessageStatus.BOUNCED);
    }
}
