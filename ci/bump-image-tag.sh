#!/usr/bin/env bash
# Troca a tag das três imagens no overlay da Azure. O ArgoCD detecta o commit e sincroniza o AKS.
# Edição pontual com sed: `kustomize edit` reescreveria o arquivo inteiro e apagaria os comentários.
# Uso: ci/bump-image-tag.sh 0.2.0
set -euo pipefail
tag="${1:?informe a tag, ex.: 0.2.0}"
[[ "$tag" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "tag inválida: $tag" >&2; exit 1; }
file="$(dirname "$0")/../deploy/k8s/overlays/azure/kustomization.yaml"

for s in api dispatcher mailbox-worker; do
  sed -i "/- name: carteiro-$s\$/,/newTag:/ s/newTag: .*/newTag: $tag/" "$file"
done

n=$(grep -c "newTag: $tag\$" "$file" || true)
[[ "$n" == 3 ]] || { echo "esperava 3 imagens com a tag $tag, encontrei $n" >&2; exit 1; }
git diff --stat -- "$file"
