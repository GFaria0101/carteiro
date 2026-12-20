#!/usr/bin/env bash
# Cria (ou rotaciona) a chave de API de um cliente interno. A chave aparece uma única vez na saída;
# no banco fica só o SHA-256.
#
#   ./scripts/create-api-client.sh cobranca
#   PSQL="psql postgresql://carteiro@db.interno/carteiro" ./scripts/create-api-client.sh cobranca --rotate
set -euo pipefail

name="${1:?uso: $0 <nome-do-cliente> [--rotate]}"
rotate="${2:-}"
[[ "$name" =~ ^[a-z][a-z0-9-]{1,63}$ ]] || { echo "nome inválido: use minúsculas, dígitos e hífen" >&2; exit 2; }

PSQL="${PSQL:-docker compose exec -T postgres psql -U carteiro -d carteiro}"
key="ck_$(head -c 32 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 40)"
hash=$(printf '%s' "$key" | sha256sum | cut -d' ' -f1)

if [[ "$rotate" == "--rotate" ]]; then
  sql="UPDATE api_client SET key_hash = '$hash' WHERE name = '$name' RETURNING id;"
else
  sql="INSERT INTO api_client (id, name, key_hash) VALUES (gen_random_uuid(), '$name', '$hash') RETURNING id;"
fi

id=$($PSQL -v ON_ERROR_STOP=1 -qtAc "$sql" | head -1 | tr -d '[:space:]')
[[ -n "$id" ]] || { echo "cliente '$name' não encontrado" >&2; exit 1; }
echo "cliente: $name ($id)"
echo "chave:   $key"
echo "Guarde a chave agora: ela não pode ser recuperada."
