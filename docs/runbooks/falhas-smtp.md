# Falhas SMTP elevadas

**Alerta:** `FalhasSMTPElevadas` — mais de 20% das tentativas SMTP falhando por 10 minutos.

## Diagnóstico

```promql
sum by (outcome) (rate(carteiro_dispatcher_smtp_attempts_total[10m]))
```

`outcome` = `ok`, `transient` (4xx, timeout, conexão) ou `permanent` (5xx).

- **Muitas `transient`:** o servidor está recusando temporariamente (limite de taxa do provedor,
  greylisting, manutenção) ou inacessível. As mensagens estão em retentativa e o lag vai subir.
  - Na Azure: limites de envio do Communication Services, status do serviço, certificado do STARTTLS.
  - Teste de conexão de dentro do cluster: `kubectl -n carteiro exec deploy/dispatcher -- /dispatcher healthcheck`
    só testa o próprio processo; para o SMTP, use um pod temporário com `openssl s_client -starttls smtp
    -connect smtp.azurecomm.net:587`.
- **Muitas `permanent`:** costuma ser o remetente (domínio não verificado, `MAIL FROM` não autorizado) e
  não os destinatários. Veja o `detail` das mensagens `FAILED`:

```bash
docker compose exec mysql mysql -ucarteiro -pcarteiro dispatcher -e \
  "select last_code, detail, count(*) from delivery where status='FAILED' and updated_at > now() - interval 1 hour group by 1,2"
```

## Depois de resolver

Mensagens que esgotaram as tentativas ficaram `FAILED` e não são reenviadas sozinhas. Se o problema era
do lado do Carteiro (configuração, credencial), os clientes podem reenviar com uma `Idempotency-Key`
nova. Um reenvio em lote pela operação exige decisão explícita: o destinatário pode já ter recebido parte
delas.
