# Contrato dos eventos

Três serviços em três linguagens conversam só por Kafka. Este arquivo é o contrato: quem muda um evento
muda aqui primeiro, e os testes de cada lado (`OutboxPublishIT`, `DeliveryEventIT`, `dispatcher_test.go`,
`test_bounces.py`) conferem os campos.

Regras gerais:

- JSON em UTF-8, datas em ISO-8601 com fuso (`2026-12-20T18:00:00.123Z`).
- Todo evento tem `eventId` (UUID). Consumidores deduplicam por ele: a entrega do Kafka é *at-least-once*.
- A chave do registro é o `messageId`, então tudo sobre a mesma mensagem cai na mesma partição e
  chega em ordem.
- Campos novos são opcionais e ignorados por quem não os conhece (a API usa `ignoreUnknown`, o Go e o
  Python ignoram por padrão). Remover ou mudar o tipo de um campo exige um tópico novo (`.v2`).

## Tópicos

| Tópico | Partições | Produz | Consome | Retenção |
|---|---|---|---|---|
| `email.outbound` | 6 | API (outbox) | dispatcher | 7 dias |
| `email.delivery` | 3 | dispatcher | API | 7 dias |
| `email.bounce` | 1 | mailbox-worker | dispatcher | 7 dias |
| `email.outbound.dlq` | 1 | dispatcher | pessoas (runbook) | 30 dias |
| `email.delivery.dlq` | 1 | API | pessoas (runbook) | 30 dias |

A criação automática de tópicos fica desligada. Os tópicos são criados por `infra/kafka/create-topics.sh`
(Compose e kind) e pelo Terraform (Event Hubs, na Azure).

## `email.outbound` — pedido de envio

Gravado na tabela `outbox` na mesma transação que cria a mensagem e publicado pelo `OutboxRelay`.

```json
{
  "eventId": "0f8b4a8e-5f0e-4c39-9a51-1d7e0f3c2b11",
  "messageId": "6a1c2d0e-3b7f-4f43-8f3a-2a9d5e4b7c10",
  "client": "loja-demo",
  "to": "cliente@exemplo.com.br",
  "subject": "Seu pedido foi enviado",
  "text": "Olá! Seu pedido 1234 saiu para entrega.",
  "requestedAt": "2026-12-20T18:00:00.123Z"
}
```

O dispatcher usa `messageId` como chave de deduplicação na tabela `delivery` (MySQL): uma reentrega de
uma mensagem que já tem estado final só republica o resultado, sem mandar o e-mail de novo.

## `email.delivery` — resultado da entrega

```json
{
  "eventId": "9d2f…",
  "messageId": "6a1c2d0e-3b7f-4f43-8f3a-2a9d5e4b7c10",
  "status": "SENT",
  "smtpCode": 250,
  "attempts": 1,
  "detail": "Aceita pelo servidor SMTP na tentativa 1",
  "occurredAt": "2026-12-20T18:00:01.020Z"
}
```

| `status` | Quando | Transição na API |
|---|---|---|
| `SENT` | o servidor SMTP aceitou (2xx) | `QUEUED → SENT` |
| `SUPPRESSED` | destinatário na lista de supressão; nada é enviado | `QUEUED → SUPPRESSED` |
| `FAILED` | resposta 5xx, ou tentativas temporárias esgotadas (`MAX_ATTEMPTS`, padrão 5) | `QUEUED → FAILED` |
| `BOUNCED` | chegou um DSN de falha permanente depois do envio | `QUEUED/SENT → BOUNCED` |

`smtpCode` é nulo quando não houve conversa SMTP (supressão, falha de conexão). A API grava o
`eventId` em `processed_event` na mesma transação da mudança de estado, então reprocessar o evento não
muda nada. Transições fora da tabela acima são ignoradas e registradas no log.

## `email.bounce` — DSN lido da caixa de bounces

O mailbox-worker lê a caixa `bounces@` por IMAP (mensagens `UNSEEN`), interpreta o relatório de entrega
(RFC 3464) e encontra a mensagem original pelo cabeçalho `X-Carteiro-Id`.

```json
{
  "eventId": "uuid5(namespace, Message-ID do DSN | destinatário | messageId)",
  "messageId": "6a1c2d0e-3b7f-4f43-8f3a-2a9d5e4b7c10",
  "recipient": "nao-existe@exemplo.com.br",
  "status": "5.1.1",
  "diagnostic": "smtp; 550 5.1.1 user unknown",
  "receivedAt": "2026-12-20T18:03:00Z"
}
```

O `eventId` é derivado do `Message-ID` do DSN, do destinatário e da mensagem original (UUID v5): se o
worker cair entre publicar e marcar o DSN como lido, a republicação gera o mesmo id. A chave do registro
é o `messageId` (ou o destinatário, quando o DSN não traz `X-Carteiro-Id`). Só códigos `5.x.x` geram evento; `4.x.x` (atraso) é
registrado e descartado. O dispatcher, ao receber, grava o endereço na tabela `suppression` e publica
`BOUNCED` em `email.delivery`.

## DLQs

Um registro que não pode ser interpretado (JSON inválido, campo obrigatório faltando, `messageId` que
não é UUID) é copiado, com a mesma chave e o mesmo conteúdo, para a DLQ do consumidor
(`email.outbound.dlq` no dispatcher, `email.delivery.dlq` na API), o motivo vai para o log e o consumidor
segue em frente. Erros de infraestrutura
(banco fora, SMTP fora) **não** vão para a DLQ: o consumidor tenta de novo no lugar, sem confirmar o
offset. Ver [runbooks/dlq.md](runbooks/dlq.md).
