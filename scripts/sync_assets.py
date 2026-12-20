#!/usr/bin/env python3
"""Mantém cópias e arquivos gerados em sincronia com as fontes únicas do repositório.

- edge/nginx/nginx.conf.template      → deploy/k8s/base/edge/nginx.conf.template
- infra/kafka/create-topics.sh        → deploy/k8s/overlays/local/deps/create-topics.sh
- observability/prometheus/rules/*.yml → deploy/k8s/components/monitoring/prometheusrule.yaml
- observability/grafana/dashboards/*.json → deploy/k8s/components/monitoring/grafana-dashboard.yaml
- edge/apache/htdocs/index.html       → infra/ansible/roles/apache_portal/files/index.html

O Kustomize não lê arquivos fora da pasta do kustomization (o ArgoCD também não, por padrão) e um
papel do Ansible deve ser autocontido, por isso as cópias. Uso: python3 scripts/sync_assets.py [--check]
"""

from __future__ import annotations

import json
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
MON = ROOT / "deploy/k8s/components/monitoring"
HEADER = "# GERADO por scripts/sync_assets.py a partir de {src}. Não edite à mão.\n"


def indent(text: str, spaces: int) -> str:
    pad = " " * spaces
    return "".join(pad + line if line.strip() else line for line in text.splitlines(keepends=True))


def prometheus_rule() -> str:
    parts = []
    for path in sorted((ROOT / "observability/prometheus/rules").glob("*.yml")):
        body = path.read_text(encoding="utf-8")
        # Remove comentários de topo e a chave "groups:"; o resto vira spec.groups
        lines = [ln for ln in body.splitlines(keepends=True) if not ln.startswith("#")]
        assert lines[0].strip() == "groups:", f"{path} deve começar com 'groups:'"
        parts.append("".join(lines[1:]))
    return (
        HEADER.format(src="observability/prometheus/rules")
        + "apiVersion: monitoring.coreos.com/v1\n"
        + "kind: PrometheusRule\n"
        + "metadata:\n"
        + "  name: carteiro\n"
        + "  labels: {release: kube-prometheus-stack}\n"
        + "spec:\n"
        + "  groups:\n"
        + "".join(parts)
    )


def grafana_dashboard() -> str:
    src = ROOT / "observability/grafana/dashboards/carteiro.json"
    compact = json.dumps(json.loads(src.read_text(encoding="utf-8")), ensure_ascii=False, indent=1)
    return (
        HEADER.format(src="observability/grafana/dashboards/carteiro.json")
        + "apiVersion: v1\n"
        + "kind: ConfigMap\n"
        + "metadata:\n"
        + "  name: grafana-dashboard-carteiro\n"
        + "  labels: {grafana_dashboard: \"1\"}\n"
        + "  annotations: {grafana_folder: Carteiro}\n"
        + "data:\n"
        + "  carteiro.json: |\n"
        + indent(compact, 4)
        + "\n"
    )


def outputs() -> dict[pathlib.Path, str]:
    read = lambda p: (ROOT / p).read_text(encoding="utf-8")  # noqa: E731
    return {
        ROOT / "deploy/k8s/base/edge/nginx.conf.template": read("edge/nginx/nginx.conf.template"),
        ROOT / "deploy/k8s/overlays/local/deps/create-topics.sh": read("infra/kafka/create-topics.sh"),
        MON / "prometheusrule.yaml": prometheus_rule(),
        MON / "grafana-dashboard.yaml": grafana_dashboard(),
        ROOT / "infra/ansible/roles/apache_portal/files/index.html": read("edge/apache/htdocs/index.html"),
    }


def main() -> int:
    check = "--check" in sys.argv
    stale = []
    for path, content in outputs().items():
        current = path.read_text(encoding="utf-8") if path.exists() else None
        if current == content:
            continue
        if check:
            stale.append(str(path.relative_to(ROOT)))
        else:
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(content, encoding="utf-8", newline="\n")
            print(f"atualizado {path.relative_to(ROOT)}")
    if stale:
        print("desatualizados (rode python3 scripts/sync_assets.py):\n  " + "\n  ".join(stale), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
