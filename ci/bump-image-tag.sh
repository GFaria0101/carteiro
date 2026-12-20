#!/usr/bin/env bash
# Troca a tag das três imagens no overlay da Azure. O ArgoCD detecta o commit e sincroniza o AKS.
# Uso: ci/bump-image-tag.sh 0.2.0
set -euo pipefail
tag="${1:?informe a tag, ex.: 0.2.0}"
[[ "$tag" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "tag inválida: $tag" >&2; exit 1; }
cd "$(dirname "$0")/../deploy/k8s/overlays/azure"
registry=$(sed -n 's#.*newName: \(.*\)/carteiro-api#\1#p' kustomization.yaml)
for s in api dispatcher mailbox-worker; do
  kustomize edit set image "ghcr.io/gfaria0101/carteiro-$s=$registry/carteiro-$s:$tag"
done
git diff --stat -- kustomization.yaml
