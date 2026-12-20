# Sonda sintética falhando

**Alertas:** `SondaSemSucesso` (nenhum ciclo completo há 5 min), `SondaLenta` (p90 acima de 20 s),
`ProtocoloDeEmailFora` (uma etapa específica falhando há 3 min).

A sonda manda um e-mail de verdade pela borda e acompanha até o fim. Se ela falha, a chance de clientes
estarem sendo afetados é alta.

## 1. Qual etapa?

Painel **Carteiro → Sonda** ou no Prometheus:

```promql
carteiro_probe_protocol_up
```

| `protocol` em 0 | Significa | Vá para |
|---|---|---|
| `api` | o envio pela borda falhou (rede, chave, 5xx) ou o estado não virou `SENT` | passo 2 |
| `imap` | a mensagem não apareceu na caixa da sonda no prazo | passo 3 |
| `pop3` | apareceu, mas o POP3 não conseguiu baixar/apagar | passo 4 |

## 2. Etapa `api`

```bash
curl -s localhost:8080/healthz
docker compose logs --since 10m mailbox-worker | grep -i sonda
```

- `401`: a chave da sonda foi revogada ou o hash mudou (`api_client` no PostgreSQL).
- `429`: a sonda caiu no limite de taxa da borda; alguém está usando a chave da sonda?
- `5xx`: ver `ErrosNaApi` e logs da API.
- A mensagem ficou em `QUEUED`: o problema está depois da API. Verifique `OutboxAcumulando` e
  `LagDoDispatcher`.

## 3. Etapa `imap`

A mensagem saiu da API mas não chegou. No Kibana, busque o id que aparece no log da sonda:

```
carteiro.message_id : "<id>"
```

Isso mostra a mensagem atravessando API → dispatcher. Se o dispatcher registrou `mensagem entregue ao
SMTP`, o problema está no servidor de e-mail (fila, filtro de spam, caixa cheia). Se não registrou nada,
ver lag e falhas SMTP.

## 4. Etapa `pop3`

Normalmente credencial (senha da caixa trocada) ou porta/TLS. Teste à mão:

```bash
docker compose exec mailbox-worker python - <<'PY'
import poplib, os
p = poplib.POP3(os.environ["MAIL_HOST"], int(os.environ.get("POP3_PORT", 3110)))
p.user(os.environ["PROBE_MAILBOX"]); p.pass_(os.environ["PROBE_MAILBOX_PASSWORD"]); print(p.stat())
PY
```

## `SondaLenta`

O ciclo completa, mas devagar. Compare `carteiro_dispatcher_smtp_duration_seconds` (SMTP lento) com o
lag do consumer group (fila parada). Se só a etapa IMAP demora, o atraso é do servidor de e-mail.
