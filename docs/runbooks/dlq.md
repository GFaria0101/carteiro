# Mensagens na DLQ

**Alerta:** `MensagensNaDLQ` — algum evento foi para `email.outbound.dlq` nos últimos 15 minutos.

Evento na DLQ é evento que o consumidor não consegue interpretar: reprocessar sem corrigir a causa só
devolve ele para lá. Falhas de infraestrutura nunca vão para a DLQ ([eventos.md](../eventos.md#dlqs)).

## Ver o que chegou

```bash
docker compose exec kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 --topic email.outbound.dlq --from-beginning \
  --property print.key=true --timeout-ms 5000
docker compose logs --since 30m dispatcher | grep "registro enviado para a DLQ"
```

O log traz a chave e o motivo (`evento ilegível`, `messageId não é UUID`).

## Causas comuns

| Motivo | Causa | Correção |
|---|---|---|
| JSON inválido ou campo faltando | versão da API publicando um contrato diferente | corrigir o produtor; o contrato está em `docs/eventos.md` |
| `messageId não é UUID` | produtor de teste ou manual no tópico | descartar |

## Reprocessar

Depois de corrigir, republique os registros válidos no tópico de origem, com a mesma chave. O
dispatcher deduplica por `messageId`, então republicar algo que já foi processado não envia de novo.

```bash
docker compose exec kafka bash -c '
  /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server localhost:9092 \
    --topic email.outbound.dlq --from-beginning --timeout-ms 5000 \
    --property print.key=true --property key.separator="|" \
  | /opt/kafka/bin/kafka-console-producer.sh --bootstrap-server localhost:9092 \
    --topic email.outbound --property parse.key=true --property key.separator="|"'
```

A DLQ guarda 30 dias. Não apague registros dela; anote no incidente o que foi reprocessado.
