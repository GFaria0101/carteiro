#!/usr/bin/env python3
"""Gera observability/grafana/dashboards/carteiro.json (dashboard como código).

Uso: python3 scripts/gen_dashboard.py   (o CI falha se o JSON commitado estiver desatualizado)
"""

from __future__ import annotations

import json
import pathlib
import sys

DS = {"type": "prometheus", "uid": "prometheus"}
OUT = pathlib.Path(__file__).resolve().parent.parent / "observability/grafana/dashboards/carteiro.json"

_next_id = 0


def _id() -> int:
    global _next_id
    _next_id += 1
    return _next_id


def target(expr: str, legend: str = "", ref: str = "A") -> dict:
    return {"datasource": DS, "expr": expr, "legendFormat": legend, "refId": ref, "range": True}


def stat(title: str, expr: str, x: int, y: int, unit: str = "short", thresholds=None, w: int = 4) -> dict:
    steps = thresholds or [{"color": "green", "value": None}]
    return {
        "id": _id(), "type": "stat", "title": title, "datasource": DS,
        "gridPos": {"h": 4, "w": w, "x": x, "y": y},
        "targets": [target(expr)],
        "fieldConfig": {"defaults": {"unit": unit, "thresholds": {"mode": "absolute", "steps": steps}},
                        "overrides": []},
        "options": {"reduceOptions": {"calcs": ["lastNotNull"]}, "colorMode": "background", "graphMode": "none"},
    }


def series(title: str, targets: list[dict], x: int, y: int, unit: str = "short", w: int = 12, h: int = 8,
           stack: bool = False) -> dict:
    return {
        "id": _id(), "type": "timeseries", "title": title, "datasource": DS,
        "gridPos": {"h": h, "w": w, "x": x, "y": y},
        "targets": targets,
        "fieldConfig": {"defaults": {"unit": unit, "custom": {
            "drawStyle": "line", "lineWidth": 2, "fillOpacity": 10, "showPoints": "never",
            "stacking": {"mode": "normal" if stack else "none"}}}, "overrides": []},
        "options": {"legend": {"displayMode": "list", "placement": "bottom"}, "tooltip": {"mode": "multi"}},
    }


def row(title: str, y: int) -> dict:
    return {"id": _id(), "type": "row", "title": title, "collapsed": False, "panels": [],
            "gridPos": {"h": 1, "w": 24, "x": 0, "y": y}}


def build() -> dict:
    red_after = lambda v: [{"color": "green", "value": None}, {"color": "red", "value": v}]  # noqa: E731
    panels = [
        row("Visão geral", 0),
        stat("Último sucesso da sonda", "time() - max(carteiro_probe_last_success_timestamp_seconds)", 0, 1, "s",
             red_after(300)),
        stat("p90 de ponta a ponta (15 min)",
             "histogram_quantile(0.9, sum(rate(carteiro_probe_e2e_seconds_bucket[15m])) by (le))", 4, 1, "s",
             red_after(20)),
        stat("Aceitas por minuto", "sum(rate(carteiro_messages_accepted_total[5m])) * 60", 8, 1, "short"),
        stat("Outbox pendente", "sum(carteiro_outbox_pending)", 12, 1, "short", red_after(500)),
        stat("Lag do dispatcher",
             'sum(kafka_consumergroup_lag{consumergroup="carteiro-dispatcher",topic="email.outbound"})', 16, 1,
             "short", red_after(1000)),
        stat("Alvos fora", "count(up == 0) or vector(0)", 20, 1, "short", red_after(1)),

        row("Fluxo de mensagens", 5),
        series("Aceitas por cliente", [target("sum by (client) (rate(carteiro_messages_accepted_total[5m]))",
                                              "{{client}}")], 0, 6, "reqps"),
        series("Resultados de entrega", [target("sum by (result) (rate(carteiro_dispatcher_messages_total[5m]))",
                                                "{{result}}")], 12, 6, "reqps", stack=True),
        series("Tentativas SMTP por desfecho",
               [target("sum by (outcome) (rate(carteiro_dispatcher_smtp_attempts_total[5m]))", "{{outcome}}")],
               0, 14, "reqps", stack=True),
        series("Duração da conversa SMTP", [
            target("histogram_quantile(0.5, sum(rate(carteiro_dispatcher_smtp_duration_seconds_bucket[5m])) by (le))",
                   "p50"),
            target("histogram_quantile(0.95, sum(rate(carteiro_dispatcher_smtp_duration_seconds_bucket[5m])) by (le))",
                   "p95", "B"),
        ], 12, 14, "s"),
        series("Aceitação → SENT (API)", [
            target("histogram_quantile(0.5, sum(rate(carteiro_delivery_latency_seconds_bucket[5m])) by (le))", "p50"),
            target("histogram_quantile(0.99, sum(rate(carteiro_delivery_latency_seconds_bucket[5m])) by (le))",
                   "p99", "B"),
        ], 0, 22, "s"),
        series("Bounces e DLQ", [
            target("sum(rate(carteiro_dispatcher_bounces_total[15m])) * 900", "bounces / 15 min"),
            target("sum(increase(carteiro_dispatcher_dead_letters_total[15m]))", "DLQ / 15 min", "B"),
        ], 12, 22, "short"),

        row("Sonda sintética (SMTP, IMAP, POP3)", 30),
        series("Latência de ponta a ponta", [
            target("histogram_quantile(0.5, sum(rate(carteiro_probe_e2e_seconds_bucket[15m])) by (le))", "p50"),
            target("histogram_quantile(0.9, sum(rate(carteiro_probe_e2e_seconds_bucket[15m])) by (le))", "p90", "B"),
        ], 0, 31, "s"),
        series("Protocolos (1 = ok)", [target("carteiro_probe_protocol_up", "{{protocol}}")], 12, 31, "short"),

        row("Kafka e borda", 39),
        series("Lag por grupo e tópico",
               [target("sum by (consumergroup, topic) (kafka_consumergroup_lag)", "{{consumergroup}} · {{topic}}")],
               0, 40, "short", w=8),
        series("API por status HTTP",
               [target('sum by (status) (rate(http_server_requests_seconds_count{job="api",uri!~"/actuator.*"}[5m]))',
                       "{{status}}")], 8, 40, "reqps", w=8),
        series("Nginx (borda) e Apache (portal)", [
            target("sum(rate(nginx_http_requests_total[5m]))", "nginx req/s"),
            target("sum(nginx_connections_active)", "nginx conexões", "B"),
            target("sum(apache_workers{state=\"busy\"})", "apache workers ocupados", "C"),
        ], 16, 40, "short", w=8),
    ]
    return {
        "uid": "carteiro-overview", "title": "Carteiro", "tags": ["carteiro"], "timezone": "browser",
        "schemaVersion": 41, "version": 1, "editable": False, "refresh": "30s",
        "time": {"from": "now-1h", "to": "now"}, "panels": panels,
        "templating": {"list": []}, "annotations": {"list": []},
    }


if __name__ == "__main__":
    text = json.dumps(build(), indent=2, ensure_ascii=False) + "\n"
    if "--check" in sys.argv:
        if not OUT.exists() or OUT.read_text(encoding="utf-8") != text:
            sys.exit(f"{OUT} desatualizado: rode python3 scripts/gen_dashboard.py")
        sys.exit(0)
    OUT.write_text(text, encoding="utf-8", newline="\n")
    print(f"gerado {OUT}")
