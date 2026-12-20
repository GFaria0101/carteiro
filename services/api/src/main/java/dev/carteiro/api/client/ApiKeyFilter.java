package dev.carteiro.api.client;

import java.io.IOException;
import java.util.Optional;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

/**
 * Autentica as rotas /v1/** pelo cabeçalho X-Api-Key. Actuator e documentação ficam de fora:
 * no Kubernetes e no Compose eles não são expostos pelo proxy de borda.
 */
@Component
class ApiKeyFilter extends OncePerRequestFilter {

    static final String HEADER = "X-Api-Key";

    private final ApiClientRepository clients;

    ApiKeyFilter(ApiClientRepository clients) {
        this.clients = clients;
    }

    @Override
    protected boolean shouldNotFilter(HttpServletRequest request) {
        return !request.getRequestURI().startsWith("/v1/");
    }

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response, FilterChain chain)
            throws ServletException, IOException {
        String key = request.getHeader(HEADER);
        Optional<ApiClient> client = key == null || key.isBlank() ? Optional.empty() : clients.findActiveByKey(key);
        if (client.isEmpty()) {
            response.setStatus(HttpStatus.UNAUTHORIZED.value());
            response.setContentType(MediaType.APPLICATION_PROBLEM_JSON_VALUE);
            response.getWriter().write("""
                    {"type":"about:blank","title":"Unauthorized","status":401,\
                    "detail":"Chave de API ausente ou inválida","code":"INVALID_API_KEY"}""");
            return;
        }
        request.setAttribute(ApiClient.REQUEST_ATTRIBUTE, client.get());
        chain.doFilter(request, response);
    }
}
