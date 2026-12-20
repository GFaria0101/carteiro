#!/bin/sh
# Cria a visão de dados dos logs no Kibana (idempotente). Roda uma vez na subida do perfil "logs".
set -eu
KIBANA="${KIBANA_URL:-http://kibana:5601/kibana}"

until curl -fsS "$KIBANA/api/status" | grep -q '"level":"available"'; do
  echo "aguardando o Kibana..."
  sleep 5
done

curl -fsS -X POST "$KIBANA/api/data_views/data_view" \
  -H 'kbn-xsrf: carteiro' -H 'Content-Type: application/json' \
  -d '{"override": true, "data_view": {"id": "carteiro-logs", "title": "filebeat-*", "name": "Carteiro · logs", "timeFieldName": "@timestamp"}}' \
  >/dev/null
curl -fsS -X POST "$KIBANA/api/data_views/default" \
  -H 'kbn-xsrf: carteiro' -H 'Content-Type: application/json' \
  -d '{"data_view_id": "carteiro-logs", "force": true}' >/dev/null
echo "visão de dados carteiro-logs pronta"
