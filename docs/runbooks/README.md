# Runbooks

Cada alerta em `observability/prometheus/rules/carteiro.yml` aponta para um destes arquivos.

| Alerta | Severidade | Runbook |
|---|---|---|
| `SondaSemSucesso`, `SondaLenta`, `ProtocoloDeEmailFora` | crítica / aviso | [sonda-falhando.md](sonda-falhando.md) |
| `OutboxAcumulando` | aviso | [outbox-acumulando.md](outbox-acumulando.md) |
| `LagDoDispatcher` | aviso | [lag-do-dispatcher.md](lag-do-dispatcher.md) |
| `FalhasSMTPElevadas` | aviso | [falhas-smtp.md](falhas-smtp.md) |
| `MensagensNaDLQ` | aviso | [dlq.md](dlq.md) |
| `ErrosNaApi`, `AlvoFora` | crítica | começar pelo painel e pelos logs do serviço no Kibana |

Comandos abaixo usam o Compose. No Kubernetes, troque `docker compose exec <serviço>` por
`kubectl -n carteiro exec deploy/<serviço> --` e `docker compose logs` por `kubectl logs`.
