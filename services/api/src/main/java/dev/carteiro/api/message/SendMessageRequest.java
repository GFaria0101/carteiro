package dev.carteiro.api.message;

import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

/**
 * Pedido de envio. Destinatário e assunto não aceitam quebra de linha: eles viram cabeçalhos SMTP,
 * e um CR/LF permitiria injetar cabeçalhos (Bcc, por exemplo).
 */
public record SendMessageRequest(
        @NotBlank @Email @Size(max = 320) @Pattern(regexp = "[^\\r\\n]*") String to,
        @NotBlank @Size(max = 998) @Pattern(regexp = "[^\\r\\n]*") String subject,
        @NotBlank @Size(max = 100_000) String text) {
}
