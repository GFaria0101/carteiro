# Outbox acumulando

**Alerta:** `OutboxAcumulando` — mais de 500 eventos na outbox sem confirmação do Kafka por 5 minutos.

A API continua aceitando pedidos (por desenho, [ADR 0002](../adr/0002-outbox-transacional.md)), mas
nada está saindo. Os pedidos estão seguros no PostgreSQL.

## Diagnóstico

```promql
carteiro_outbox_pending
rate(carteiro_outbox_publish_failures_total[5m])
```

```bash
docker compose logs --since 10m api | grep -i outbox
docker compose exec postgres psql -U carteiro -c \
  "select count(*), min(created_at) from outbox where published_at is null"
```

| Sintoma | Causa provável | Ação |
|---|---|---|
| falhas de publicação crescendo, erro de conexão no log | Kafka fora ou inacessível | ver saúde do Kafka (`docker compose ps kafka`; na Azure, status do Event Hubs) |
| `UNKNOWN_TOPIC_OR_PARTITION` | tópico não existe (criação automática é desligada) | rodar `infra/kafka/create-topics.sh` |
| `SASL authentication failed` | connection string do Event Hubs trocada | atualizar o segredo no Key Vault; o CSI sincroniza |
| sem falhas, mas o número cresce | relay parado (pod reiniciando, lock) | logs da API, reiniciar as réplicas |

## Depois que volta

O relay publica o atraso sozinho, com o intervalo voltando a 500 ms após o primeiro sucesso. Acompanhe
`carteiro_outbox_pending` cair e o lag do dispatcher subir e descer em seguida. Nenhuma ação manual é
necessária para os pedidos represados.
