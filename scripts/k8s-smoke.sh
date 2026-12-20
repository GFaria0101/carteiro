#!/usr/bin/env bash
# Teste de fumaça no Kubernetes: sobe o overlay local num cluster kind, espera tudo ficar pronto e roda
# o mesmo teste de ponta a ponta do Compose através de um port-forward para a borda.
#
#   ./scripts/k8s-smoke.sh            cria o cluster "carteiro" se não existir
#   KEEP_CLUSTER=1 ./scripts/k8s-smoke.sh
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/lib/common.sh

CLUSTER="${CLUSTER:-carteiro}"
NS=carteiro
VERSION="${VERSION:-dev}"
CTX="kind-$CLUSTER"
k() { kubectl --context "$CTX" -n "$NS" "$@"; }

if ! grep -qx "$CLUSTER" < <(kind get clusters 2>/dev/null); then
  log "criando cluster kind $CLUSTER"
  previous=$(kubectl config current-context 2>/dev/null || true)
  kind create cluster --name "$CLUSTER" --wait 120s
  # kind troca o contexto padrão; devolve o que estava em uso
  [[ -n "$previous" ]] && kubectl config use-context "$previous" >/dev/null
fi

log "construindo e carregando imagens ($VERSION)"
for s in api dispatcher mailbox-worker; do
  docker build -q -t "ghcr.io/gfaria0101/carteiro-$s:$VERSION" --build-arg VERSION="$VERSION" "services/$s" >/dev/null
  kind load docker-image --name "$CLUSTER" "ghcr.io/gfaria0101/carteiro-$s:$VERSION"
done

log "aplicando deploy/k8s/overlays/local"
kubectl --context "$CTX" apply -k deploy/k8s/overlays/local >/dev/null

log "aguardando dependências e serviços"
k rollout status statefulset/postgres statefulset/mysql statefulset/kafka --timeout=300s
k wait --for=condition=complete job/kafka-topics --timeout=300s
for d in greenmail api dispatcher edge mailbox-worker; do
  k rollout status "deployment/$d" --timeout=300s
done

log "port-forward da borda"
k port-forward svc/edge 18080:8080 >/tmp/carteiro-pf.log 2>&1 &
pf=$!
trap 'kill $pf 2>/dev/null || true; [[ -n "${KEEP_CLUSTER:-}" ]] || kind delete cluster --name "$CLUSTER"' EXIT
wait_until 30 "port-forward" curl -fsS http://127.0.0.1:18080/healthz

EDGE_URL=http://127.0.0.1:18080 WORKER_EXEC="kubectl --context $CTX -n $NS exec -i deploy/mailbox-worker --" \
  ./scripts/e2e.sh
