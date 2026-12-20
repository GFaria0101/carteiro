package dev.carteiro.api.message;

import java.util.Set;

/**
 * Estados de uma mensagem. A transição só acontece a partir dos estados permitidos, o que torna
 * eventos repetidos ou fora de ordem inofensivos: o primeiro resultado final vence, e apenas um
 * bounce pode chegar depois de um envio.
 */
public enum MessageStatus {
    QUEUED,
    SENT,
    SUPPRESSED,
    FAILED,
    BOUNCED;

    public Set<MessageStatus> allowedFrom() {
        return switch (this) {
            case QUEUED -> Set.of();
            case SENT, SUPPRESSED, FAILED -> Set.of(QUEUED);
            case BOUNCED -> Set.of(QUEUED, SENT);
        };
    }
}
