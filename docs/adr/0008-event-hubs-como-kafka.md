# 0008 — Event Hubs como Kafka na Azure

**Status:** aceita · dezembro de 2026

## Contexto

Na Azure, as opções para Kafka são: operar Kafka no AKS (Strimzi), usar um serviço de terceiro
(Confluent Cloud) ou usar o endpoint Kafka do Event Hubs.

## Decisão

Event Hubs Standard com o endpoint Kafka. Cada tópico vira um event hub, criado pelo Terraform com as
mesmas partições e retenção do ambiente local. Os três serviços recebem `SASL_SSL`/`PLAIN` por variável
de ambiente; o código é o mesmo.

## Consequências

- Sem produtor idempotente nem transações: `KAFKA_ENABLE_IDEMPOTENCE=false`. A correção não depende
  disso ([ADR 0004](0004-pelo-menos-uma-vez.md)).
- Sem criação automática de tópicos, o que já era a regra no ambiente local.
- Limites por *throughput unit*. O alerta de requisições limitadas do Azure Monitor avisa antes de
  virar atraso no dispatcher.
- Sem Kafka Connect, o que reforça a escolha do relay próprio em vez de Debezium
  ([ADR 0002](0002-outbox-transacional.md)).
- O caminho de saída, se o volume crescer ou faltar alguma API do Kafka, é Strimzi no próprio AKS: só a
  configuração de conexão muda.
