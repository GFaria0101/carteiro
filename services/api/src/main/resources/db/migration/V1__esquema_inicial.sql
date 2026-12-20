-- Cliente interno que usa a API (sistema de cobrança, loja, monitor sintético...).
-- A chave nunca é guardada: só o SHA-256 dela.
CREATE TABLE api_client (
    id          UUID PRIMARY KEY,
    name        VARCHAR(64)  NOT NULL UNIQUE,
    key_hash    CHAR(64)     NOT NULL UNIQUE,
    active      BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE message (
    id               UUID PRIMARY KEY,
    client_id        UUID          NOT NULL REFERENCES api_client (id),
    idempotency_key  VARCHAR(100)  NOT NULL,
    request_hash     CHAR(64)      NOT NULL,
    recipient        VARCHAR(320)  NOT NULL,
    subject          VARCHAR(998)  NOT NULL,
    body             TEXT          NOT NULL,
    status           VARCHAR(16)   NOT NULL,
    attempts         INT           NOT NULL DEFAULT 0,
    last_smtp_code   INT,
    created_at       TIMESTAMPTZ   NOT NULL,
    updated_at       TIMESTAMPTZ   NOT NULL,
    CONSTRAINT message_status_ck CHECK (status IN ('QUEUED', 'SENT', 'SUPPRESSED', 'FAILED', 'BOUNCED')),
    CONSTRAINT message_idempotency_uk UNIQUE (client_id, idempotency_key)
);

CREATE INDEX message_status_idx ON message (status, created_at);

-- Histórico visível para o cliente e para o suporte
CREATE TABLE message_event (
    id           BIGSERIAL PRIMARY KEY,
    message_id   UUID         NOT NULL REFERENCES message (id),
    status       VARCHAR(16)  NOT NULL,
    detail       VARCHAR(512),
    occurred_at  TIMESTAMPTZ  NOT NULL
);

CREATE INDEX message_event_message_idx ON message_event (message_id, id);

-- Transactional outbox: gravada na mesma transação da mensagem e publicada no Kafka depois
CREATE TABLE outbox (
    id            BIGSERIAL PRIMARY KEY,
    event_id      UUID          NOT NULL UNIQUE,
    topic         VARCHAR(128)  NOT NULL,
    message_key   VARCHAR(64)   NOT NULL,
    event_type    VARCHAR(64)   NOT NULL,
    payload       JSONB         NOT NULL,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT now(),
    published_at  TIMESTAMPTZ
);

CREATE INDEX outbox_pending_idx ON outbox (id) WHERE published_at IS NULL;

-- Eventos de entrega já aplicados (consumidor idempotente)
CREATE TABLE processed_event (
    event_id      UUID PRIMARY KEY,
    processed_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
