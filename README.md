# Carteiro

[![ci](https://github.com/GFaria0101/carteiro/actions/workflows/ci.yml/badge.svg)](https://github.com/GFaria0101/carteiro/actions/workflows/ci.yml)

*Leia em [português](README.pt-BR.md).*

Carteiro ("mail carrier" in Portuguese) is a transactional e-mail platform: client systems send
"order shipped" or "reset your password" e-mails through an HTTP API, and Carteiro delivers them over SMTP,
retries, processes bounces, suppresses bad addresses and tells the client what happened.

It is a small system built to exercise the whole path end to end: event-driven services in three
languages, explicit delivery guarantees, e-mail protocols (SMTP, IMAP, POP3), observability, and the
infrastructure pipeline up to Azure.

```mermaid
flowchart LR
  client([Client]) -->|X-Api-Key| nginx[Nginx edge] --> api[API · Java]
  api --> pg[(PostgreSQL)]
  api -->|outbox| kafka{{Kafka}}
  kafka --> disp[Dispatcher · Go] -->|SMTP| smtp[Mail server]
  disp --> my[(MySQL)]
  disp -->|delivery result| kafka --> api
  worker[mailbox-worker · Python] -->|IMAP / POP3| smtp
  worker -->|bounces| kafka
  ops([Ops]) --> apache[Apache portal] --> obs[Grafana · Prometheus · Alertmanager · Kibana]
```

## What is in here

| Area | What | Where |
|---|---|---|
| API | Java 25, Spring Boot 4.2: API keys, idempotency keys, message state machine, transactional outbox, Kafka consumer with DLQ | [`services/api`](services/api) |
| Dispatcher | Go 1.26: Kafka consumer, suppression list in MySQL, SMTP with retry/backoff, redelivery dedup | [`services/dispatcher`](services/dispatcher) |
| Mailbox worker | Python 3.13: synthetic probe (send → IMAP → POP3) and bounce processing (DSN over IMAP) | [`services/mailbox-worker`](services/mailbox-worker) |
| Messaging | Kafka (KRaft) locally, Event Hubs Kafka endpoint on Azure; 5 topics, no auto-create | [`infra/kafka`](infra/kafka), [`docs/eventos.md`](docs/eventos.md) |
| Databases | PostgreSQL owned by the API, MySQL owned by the dispatcher | [ADR 0003](docs/adr/0003-um-banco-por-servico.md) |
| Web tier | Nginx edge (per-key rate limit, JSON logs) and Apache ops portal (Basic Auth, reverse proxy, Grafana auth proxy) | [`edge/`](edge) |
| Observability | Prometheus (9 alert rules with runbooks), Alertmanager (e-mail via SMTP), generated Grafana dashboard, Filebeat → Elasticsearch → Kibana with ECS logs | [`observability/`](observability), [`docs/runbooks`](docs/runbooks) |
| Kubernetes | Kustomize base + `local` (kind) and `azure` overlays, monitoring component, NetworkPolicies, HPA, PDB | [`deploy/k8s`](deploy/k8s) |
| GitOps | ArgoCD app-of-apps, AppProject with sync window | [`deploy/argocd`](deploy/argocd) |
| Azure | Terraform: AKS, Event Hubs, PostgreSQL/MySQL Flexible, Key Vault + Workload Identity, Communication Services (SMTP), ACR, ops VM | [`infra/terraform/azure`](infra/terraform/azure), [`docs/azure.md`](docs/azure.md) |
| Rancher | Terraform importing AKS into Rancher: project, quotas, role bindings | [`infra/terraform/rancher`](infra/terraform/rancher) |
| Config management | Ansible (Apache portal, Jenkins agent, Puppet agent) and Puppet/OpenVox (SSH, chrony, sysctl, auditd, node_exporter) | [`infra/ansible`](infra/ansible), [`infra/puppet`](infra/puppet) |
| CI/CD | GitHub Actions, GitLab CI, Jenkins, Azure Pipelines, all calling the same `Makefile` targets | [ADR 0010](docs/adr/0010-pipelines.md) |
| Scripts | Bash (e2e, kind smoke test, validation) and Python (dashboard generator, asset sync) | [`scripts/`](scripts) |

## Run it

Requirements: Docker with Compose, GNU Make, Bash, Python 3, curl.

```bash
make up          # builds the images and starts everything; waits for health checks
make e2e         # end-to-end test against the running stack
make up-logs     # same as up, plus Elasticsearch, Kibana and Filebeat
make down        # stops and removes volumes
```

Send an e-mail:

```bash
curl -s localhost:8080/v1/messages \
  -H 'X-Api-Key: loja-demo-key' -H 'Idempotency-Key: pedido-1234' -H 'Content-Type: application/json' \
  -d '{"to":"cliente@exemplo.com.br","subject":"Seu pedido foi enviado","text":"Pedido 1234 a caminho."}'
# → 202 {"id":"…","status":"QUEUED",…}
curl -s localhost:8080/v1/messages/<id> -H 'X-Api-Key: loja-demo-key'
# → {"status":"SENT", "events":[…]}
```

| URL | What | Login |
|---|---|---|
| http://localhost:8080 | API through the Nginx edge | `X-Api-Key: loja-demo-key` |
| http://localhost:8090 | ops portal (Grafana, Prometheus, Alertmanager, Kibana) | `ops` / `ops` |

Demo API keys and passwords exist only in the `local` profile and the local overlay.

## Tests

| Command | What it runs |
|---|---|
| `make test-api` | JUnit unit tests and integration tests with Testcontainers (real PostgreSQL and Kafka) |
| `make test-dispatcher` | `gofmt`, `go vet`, unit tests with a fake SMTP server; MySQL integration when `MYSQL_TEST_DSN` is set |
| `make test-worker` | `ruff` and `pytest` (DSN parsing, probe, bounce publishing) |
| `make e2e` | API → outbox → Kafka → dispatcher → SMTP → state `SENT`; idempotency; probe over IMAP/POP3; bounce → `BOUNCED` → suppression → `SUPPRESSED`; edge rate limit; portal auth |
| `./scripts/k8s-smoke.sh` | builds the images, deploys the `local` overlay to a kind cluster and runs the same e2e |
| `make lint-infra` | shellcheck, Kustomize render + kubeconform, ansible-lint (production profile), puppet-lint + catalog compile, terraform fmt/validate |
| `make test-terraform` | `terraform test` with mocked providers (prod, cheaper staging, invalid input) |
| `make test-ansible-portal` | applies the Apache portal role to the local machine twice (second run must change nothing) — disposable VM/runner only |

GitHub Actions runs all of the above on every push.

## What is verified and what is not

- **Runs for real in CI (GitHub Actions):** all service tests, infrastructure linting, Terraform tests
  with mocked providers, the Ansible portal role applied to an Ubuntu runner, and the full e2e on Docker
  Compose and on Kubernetes (kind).
- **Written and validated, not executed against real infrastructure:** the Azure Terraform (plan-level
  tests only), the Rancher Terraform (validate), the `azure` overlay (rendered and schema-validated),
  ArgoCD manifests (schema-validated), Puppet (catalog compiled in `--noop`), and the GitLab CI, Jenkins
  and Azure Pipelines definitions. Those pipelines call the same `make` targets that GitHub Actions runs.

## Documentation

- [Architecture](docs/arquitetura.md) — components, message lifecycle, guarantees, observability
- [Event contracts](docs/eventos.md) — topics, payloads, dedup and DLQ rules
- [Azure](docs/azure.md) — production design, delivery flow, bootstrap
- [Decision records](docs/adr) — Kafka vs RabbitMQ, outbox, at-least-once, Nginx/Apache, Ansible/Puppet, ArgoCD/Rancher…
- [Runbooks](docs/runbooks) — one per alert

Docs, ADRs and commit messages are in Portuguese.

## License

[MIT](LICENSE)
