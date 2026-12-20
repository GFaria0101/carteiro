# 0001 — Kafka em vez de RabbitMQ

**Status:** aceita · dezembro de 2026

## Contexto

O Carteiro tem três fluxos assíncronos: pedido de envio (API → dispatcher), resultado (dispatcher → API) e
bounce (mailbox-worker → dispatcher). Os requisitos que pesam:

- Reprocessar depois de um incidente: se o dispatcher gravou resultados errados por uma hora, quero
  reler aquela hora de `email.outbound`.
- Ordem por mensagem: o resultado de uma mensagem não pode passar na frente do pedido.
- Escalar o dispatcher horizontalmente sem coordenação manual.
- Ter um equivalente gerenciado na Azure.

## Decisão

Kafka, com tópicos particionados pelo `messageId`, consumer groups e retenção de 7 dias.

## Alternativas

- **RabbitMQ (quorum queues).** Ótimo para filas de trabalho e roteamento flexível, com DLX e TTL prontos.
  Mas a mensagem some depois do *ack*: reprocessar exige guardar cópias em outro lugar. Ordem com vários
  consumidores exige *single active consumer* ou consistent-hash exchange. Na Azure, seria operado por
  mim (não há serviço gerenciado de primeira parte).
- **Azure Service Bus.** Gerenciado, tem sessões para ordem, mas prende o código à Azure e não roda
  localmente com fidelidade.

## Consequências

- Retentativa com atraso não vem pronta (no RabbitMQ seria TTL + DLX). O dispatcher tenta de novo no
  próprio processo, com backoff, e só confirma o offset no fim. Uma mensagem lenta segura a partição
  enquanto isso; com 6 partições e no máximo 5 tentativas (teto de 30 s), aceitei o custo.
- DLQ é um tópico comum (`*.dlq`) escrito pelo consumidor, não um recurso do broker.
- Na Azure, o Event Hubs fala o protocolo Kafka ([ADR 0008](0008-event-hubs-como-kafka.md)).
