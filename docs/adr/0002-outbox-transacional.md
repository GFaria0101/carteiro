# 0002 — Outbox transacional na API

**Status:** aceita · dezembro de 2026

## Contexto

Quando a API responde `202 Accepted`, o cliente considera o e-mail encaminhado. Gravar no PostgreSQL e
publicar no Kafka são duas operações em sistemas diferentes: se uma funciona e a outra não, ou o pedido
some (publicou nada, mas respondeu 202) ou existe um evento de uma mensagem que não está no banco.

## Decisão

A API grava a mensagem e uma linha na tabela `outbox` na mesma transação. Um *relay* no mesmo processo
lê lotes com `SELECT … FOR UPDATE SKIP LOCKED`, publica, espera o *ack* de cada registro e só então
marca `published_at`. Falhas de publicação aumentam o intervalo (500 ms dobrando até 30 s) e a métrica
`carteiro_outbox_pending` mostra o tamanho da fila.

## Alternativas

- **Publicar direto depois do commit.** Simples, mas perde eventos quando o processo cai entre o commit e
  o envio, ou quando o Kafka está fora.
- **CDC com Debezium.** Lê o WAL do PostgreSQL e não precisa de relay no código. É o caminho se o volume
  crescer, mas acrescenta Kafka Connect para operar e não é suportado da mesma forma no Event Hubs.

## Consequências

- Kafka fora não derruba a API: ela continua aceitando, e a outbox acumula.
- Um evento pode ser publicado duas vezes (o relay cai depois do *ack* e antes do `UPDATE`). Os
  consumidores precisam deduplicar ([ADR 0004](0004-pelo-menos-uma-vez.md)).
- `SKIP LOCKED` permite várias réplicas da API rodando o relay sem publicar o mesmo lote em paralelo.
- A tabela precisa de limpeza: linhas publicadas há mais de 7 dias podem ser apagadas por um job.
