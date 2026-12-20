package dev.carteiro.api.message;

import java.net.URI;
import java.util.UUID;

import dev.carteiro.api.client.ApiClient;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Pattern;
import org.springframework.http.ResponseEntity;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@Validated
@RequestMapping("/v1/messages")
class MessageController {

    private final MessageService service;

    MessageController(MessageService service) {
        this.service = service;
    }

    @PostMapping
    ResponseEntity<MessageView> send(
            @RequestAttribute(ApiClient.REQUEST_ATTRIBUTE) ApiClient client,
            @RequestHeader("Idempotency-Key") @Pattern(regexp = "[A-Za-z0-9._:-]{8,100}") String idempotencyKey,
            @Valid @RequestBody SendMessageRequest request) {
        MessageService.Accepted accepted = service.accept(client, idempotencyKey, request);
        // 202: aceita para entrega assíncrona. Uma repetição devolve 200 com a mensagem original.
        return ResponseEntity.status(accepted.replayed() ? 200 : 202)
                .location(URI.create("/v1/messages/" + accepted.message().id()))
                .header("Idempotent-Replayed", String.valueOf(accepted.replayed()))
                .body(accepted.message());
    }

    @GetMapping("/{id}")
    MessageView get(@RequestAttribute(ApiClient.REQUEST_ATTRIBUTE) ApiClient client, @PathVariable UUID id) {
        return service.find(client, id);
    }
}
