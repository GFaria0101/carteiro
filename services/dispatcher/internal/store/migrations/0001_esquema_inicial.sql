-- Lista de supressão: endereços que não recebem mais e-mails (bounce permanente, reclamação, pedido)
CREATE TABLE suppression (
    address            VARCHAR(320) NOT NULL PRIMARY KEY,
    reason             VARCHAR(64)  NOT NULL,
    source_message_id  CHAR(36)     NULL,
    created_at         TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Estado da entrega de cada mensagem: deduplica reentregas do Kafka
CREATE TABLE delivery (
    message_id  CHAR(36)     NOT NULL PRIMARY KEY,
    recipient   VARCHAR(320) NOT NULL,
    status      VARCHAR(16)  NOT NULL,
    attempts    INT          NOT NULL DEFAULT 0,
    last_code   INT          NULL,
    detail      VARCHAR(512) NULL,
    event_id    CHAR(36)     NULL,
    created_at  TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at  TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    KEY delivery_status_idx (status, updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Cada conversa SMTP, para investigação do suporte
CREATE TABLE delivery_attempt (
    id           BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
    message_id   CHAR(36)     NOT NULL,
    attempt      INT          NOT NULL,
    smtp_code    INT          NULL,
    error        VARCHAR(512) NULL,
    duration_ms  INT          NOT NULL,
    created_at   TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY attempt_message_idx (message_id, attempt)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
