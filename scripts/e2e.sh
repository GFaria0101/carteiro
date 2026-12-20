#!/usr/bin/env bash
# Teste de ponta a ponta contra o ambiente do Compose (ou qualquer ambiente com a mesma borda).
# Cobre: borda Nginx, API, outbox → Kafka, dispatcher → SMTP, sonda IMAP/POP3, bounce via IMAP →
# supressão no MySQL, idempotência e limite de taxa.
#
#   EDGE_URL=http://localhost:8080 ./scripts/e2e.sh
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/lib/common.sh

EDGE_URL="${EDGE_URL:-http://localhost:8080}"
API_KEY="${API_KEY:-loja-demo-key}"
# Como executar comandos no contêiner do mailbox-worker (Compose por padrão; no Kubernetes, kubectl exec)
WORKER_EXEC="${WORKER_EXEC:-docker compose exec -T mailbox-worker}"
# Portal de operação (Apache); vazio pula as verificações do portal (ex.: no kind, onde ele não roda)
PORTAL_URL="${PORTAL_URL:-}"
PORTAL_AUTH="${PORTAL_AUTH:-ops:ops}"
RUN_ID="e2e-$(date +%s)-$RANDOM"

body() { printf '{"to":"%s","subject":"%s","text":"%s"}' "$1" "$2" "${3:-Mensagem do teste de ponta a ponta.}"; }

send() { # send <idempotency-key> <json>  → imprime "status corpo"
  local out
  out=$(curl -sS -o /tmp/carteiro-e2e.json -w '%{http_code}' -X POST "$EDGE_URL/v1/messages" \
    -H "X-Api-Key: $API_KEY" -H "Idempotency-Key: $1" -H 'Content-Type: application/json' --data-binary "$2")
  printf '%s %s' "$out" "$(cat /tmp/carteiro-e2e.json)"
}

status_of() {
  json_get "$(curl -sS "$EDGE_URL/v1/messages/$1" -H "X-Api-Key: $API_KEY")" status
}

has_status() { [[ "$(status_of "$1")" == "$2" ]]; }

log "borda responde"
curl -fsS "$EDGE_URL/healthz" >/dev/null || fail "borda fora do ar em $EDGE_URL"
code=$(curl -s -o /dev/null -w '%{http_code}' "$EDGE_URL/actuator/health")
[[ "$code" == 404 ]] || fail "actuator não deveria ser publicado pela borda (HTTP $code)"
ok "healthz 200 e actuator escondido"

log "chave inválida é recusada"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$EDGE_URL/v1/messages" -H 'X-Api-Key: errada' \
  -H "Idempotency-Key: $RUN_ID-bad" -H 'Content-Type: application/json' --data-binary "$(body a@exemplo.test oi)")
[[ "$code" == 401 ]] || fail "esperava 401, veio $code"
ok "401"

log "envio aceito e entregue via SMTP"
recipient="cliente.$RUN_ID@exemplo.test"
read -r code json <<<"$(send "$RUN_ID-1" "$(body "$recipient" "Pedido $RUN_ID")")"
[[ "$code" == 202 ]] || fail "esperava 202, veio $code: $json"
id=$(json_get "$json" id)
wait_until 30 "mensagem $id em SENT" has_status "$id" SENT
ok "mensagem $id SENT"

log "repetição com a mesma chave devolve a mesma mensagem"
read -r code json <<<"$(send "$RUN_ID-1" "$(body "$recipient" "Pedido $RUN_ID")")"
[[ "$code" == 200 && "$(json_get "$json" id)" == "$id" ]] || fail "idempotência quebrada: $code $json"
ok "200 com o mesmo id"

log "sonda sintética: API → Kafka → SMTP → IMAP → POP3"
$WORKER_EXEC python -m mailbox_worker probe-once || fail "sonda falhou"
ok "sonda completou o ciclo"

log "bounce lido via IMAP suprime o destinatário"
$WORKER_EXEC python -m mailbox_worker fake-bounce --message-id "$id" --recipient "$recipient"
wait_until 60 "mensagem $id em BOUNCED" has_status "$id" BOUNCED
read -r code json <<<"$(send "$RUN_ID-2" "$(body "$recipient" "Outro pedido $RUN_ID")")"
id2=$(json_get "$json" id)
wait_until 30 "mensagem $id2 em SUPPRESSED" has_status "$id2" SUPPRESSED
ok "BOUNCED e próximo envio SUPPRESSED"

log "limite de taxa na borda"
# Um único curl com 100 conexões paralelas: rápido o bastante para passar de 50 req/s + rajada de 100
codes=$(curl -s --parallel --parallel-immediate --parallel-max 100 -o /dev/null -w '%{http_code}\n' \
  -H "X-Api-Key: rate-$RUN_ID" "$EDGE_URL/v1/messages/00000000-0000-0000-0000-000000000000?n=[1-300]")
grep -q '^429$' <<<"$codes" || fail "nenhuma resposta 429 em 300 requisições simultâneas"
ok "$(grep -c '^429$' <<<"$codes") de 300 recusadas com 429"

if [[ -n "$PORTAL_URL" ]]; then
  log "portal de operação (Apache)"
  code=$(curl -s -o /dev/null -w '%{http_code}' "$PORTAL_URL/")
  [[ "$code" == 401 ]] || fail "portal sem login devolveu $code"
  code=$(curl -s -o /dev/null -w '%{http_code}' -H 'X-WEBAUTH-USER: admin' "$PORTAL_URL/grafana/api/user")
  [[ "$code" == 401 ]] || fail "cabeçalho X-WEBAUTH-USER forjado devolveu $code"
  user=$(curl -fsS -u "$PORTAL_AUTH" "$PORTAL_URL/grafana/api/user")
  [[ "$(json_get "$user" login)" == "${PORTAL_AUTH%%:*}" ]] || fail "Grafana não recebeu o usuário do portal: $user"
  ok "401 sem login, cabeçalho forjado recusado, usuário repassado ao Grafana"
fi

log "tudo certo"
