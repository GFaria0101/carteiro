"""Métricas Prometheus do mailbox-worker."""

from prometheus_client import Counter, Gauge, Histogram

PROBE_RUNS = Counter("carteiro_probe_runs_total", "Execuções da sonda de ponta a ponta", ["result"])
PROBE_FAILURES = Counter("carteiro_probe_failures_total", "Falhas da sonda por etapa", ["stage"])
PROBE_E2E = Histogram(
    "carteiro_probe_e2e_seconds",
    "Da aceitação pela API até a mensagem aparecer na caixa via IMAP",
    buckets=(0.25, 0.5, 1, 2, 3, 5, 8, 13, 21, 34, 55, 90),
)
PROBE_LAST_SUCCESS = Gauge("carteiro_probe_last_success_timestamp_seconds", "Último sucesso da sonda")
PROTOCOL_UP = Gauge("carteiro_probe_protocol_up", "Resultado da última verificação por protocolo", ["protocol"])

BOUNCES_READ = Counter("carteiro_bounces_read_total", "Mensagens lidas na caixa de bounces", ["kind"])
BOUNCES_PUBLISHED = Counter("carteiro_bounces_published_total", "Bounces publicados em email.bounce")
BOUNCE_ERRORS = Counter("carteiro_bounce_errors_total", "Falhas ao processar a caixa de bounces")
