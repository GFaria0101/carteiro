package dev.carteiro.api.message;

import dev.carteiro.api.client.ApiKeys;

/** Impressão digital do pedido: a mesma chave de idempotência com outro conteúdo é recusada. */
final class RequestHash {

    private RequestHash() {
    }

    static String of(SendMessageRequest request) {
        // Separador que não pode aparecer em destinatário nem em assunto (ambos sem quebra de linha)
        return ApiKeys.sha256(request.to().trim().toLowerCase() + "\n" + request.subject() + "\n" + request.text());
    }
}
