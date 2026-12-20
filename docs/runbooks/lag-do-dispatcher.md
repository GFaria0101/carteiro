# Lag do dispatcher

**Alerta:** `LagDoDispatcher` — mais de 1000 mensagens esperando em `email.outbound` por 5 minutos.

## Diagnóstico

```promql
sum by (partition) (kafka_consumergroup_lag{consumergroup="carteiro-dispatcher", topic="email.outbound"})
sum(rate(carteiro_dispatcher_messages_total[5m])) by (status)
histogram_quantile(0.9, sum(rate(carteiro_dispatcher_smtp_duration_seconds_bucket[5m])) by (le))
```

| Sintoma | Causa provável | Ação |
|---|---|---|
| lag em todas as partições, vazão normal | pico de pedidos (campanha) | escalar o dispatcher até 6 réplicas (uma por partição) |
| lag em uma partição só | mensagem lenta em retentativa, ou réplica travada | logs com `falha temporária no SMTP`; reiniciar a réplica dona da partição |
| vazão perto de zero, SMTP lento | servidor SMTP degradado | ver [falhas-smtp.md](falhas-smtp.md) |
| vazão zero, erros de MySQL no log | banco do dispatcher fora | o consumidor tenta no lugar e não perde nada; restaurar o MySQL |

```bash
# Compose
docker compose up -d --scale dispatcher=3
# Kubernetes
kubectl -n carteiro scale deploy/dispatcher --replicas=6
```

Mais réplicas que partições (6) não aumentam a vazão: as extras ficam ociosas.
