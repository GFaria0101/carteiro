#!/usr/bin/env bash
# Renderiza cada overlay do Kustomize e valida os objetos contra os schemas do Kubernetes (kubeconform).
# CRDs (ServiceMonitor, PrometheusRule, SecretProviderClass, Application do ArgoCD) são validados pelo
# catálogo de schemas da comunidade.
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/lib/common.sh

K8S_VERSION="${K8S_VERSION:-1.33.0}"
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

log "cópias e arquivos gerados em sincronia"
"$PY" scripts/sync_k8s_assets.py --check

for overlay in deploy/k8s/overlays/*/; do
  name=$(basename "$overlay")
  log "renderizando $name"
  kubectl kustomize "$overlay" > "$out/$name.yaml"
done
find deploy/argocd -name "*.yaml" -not -path "*/install/*" -exec cp {} "$out/" \;

log "kubeconform (Kubernetes $K8S_VERSION)"
src="$out"
command -v cygpath >/dev/null 2>&1 && src=$(cygpath -m "$out")  # Git Bash no Windows
MSYS_NO_PATHCONV=1 docker run --rm -v "$src:/manifests:ro" ghcr.io/yannh/kubeconform:v0.7.0 \
  -strict -summary -kubernetes-version "$K8S_VERSION" \
  -schema-location default \
  -schema-location 'https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json' \
  /manifests
ok "manifestos válidos"
