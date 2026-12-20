#!/usr/bin/env bash
# Funções compartilhadas pelos scripts de teste e operação.

PY="${PYTHON:-python3}"
"$PY" -c "" >/dev/null 2>&1 || PY=python

log()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
ok()   { printf '\033[1;32m ok\033[0m %s\n' "$*"; }
fail() { printf '\033[1;31mERRO\033[0m %s\n' "$*" >&2; exit 1; }

# json_get '<json>' 'campo'  → valor do campo de primeiro nível (vazio se ausente)
json_get() {
  "$PY" -c 'import json,sys; d=json.loads(sys.argv[1] or "{}"); v=d.get(sys.argv[2]); print("" if v is None else v)' "$1" "$2"
}

# wait_until <segundos> <descrição> <comando...>
wait_until() {
  local timeout=$1 what=$2; shift 2
  local deadline=$((SECONDS + timeout))
  until "$@" >/dev/null 2>&1; do
    (( SECONDS < deadline )) || fail "tempo esgotado esperando: $what"
    sleep 1
  done
}
