package dev.carteiro.api.client;

import java.util.UUID;

/** Sistema interno autenticado pela chave de API. */
public record ApiClient(UUID id, String name) {

    public static final String REQUEST_ATTRIBUTE = "carteiro.apiClient";
}
