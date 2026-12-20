#!/bin/bash
# Cria os tópicos do Carteiro (idempotente). Partições: email.outbound escala com réplicas do dispatcher.
set -euo pipefail
BOOTSTRAP="${KAFKA_BOOTSTRAP:-kafka:9092}"
KT=/opt/kafka/bin/kafka-topics.sh

create() {
  local topic=$1 partitions=$2 retention_ms=$3
  "$KT" --bootstrap-server "$BOOTSTRAP" --create --if-not-exists --topic "$topic" \
    --partitions "$partitions" --replication-factor "${REPLICATION_FACTOR:-1}" \
    --config retention.ms="$retention_ms" --config min.insync.replicas="${MIN_ISR:-1}"
}

week=$((7 * 24 * 3600 * 1000))
create email.outbound       6 "$week"
create email.delivery       3 "$week"
create email.bounce         1 "$week"
create email.outbound.dlq   1 $((4 * week))
create email.delivery.dlq   1 $((4 * week))

"$KT" --bootstrap-server "$BOOTSTRAP" --list
