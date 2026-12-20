# Carteiro

[![ci](https://github.com/GFaria0101/carteiro/actions/workflows/ci.yml/badge.svg)](https://github.com/GFaria0101/carteiro/actions/workflows/ci.yml)

*Read in [English](README.md).*

O Carteiro é uma plataforma de e-mail transacional: sistemas clientes pedem, por uma API HTTP, o envio de
e-mails como "seu pedido foi enviado" ou "redefina sua senha", e o Carteiro entrega por SMTP, tenta de
novo quando precisa, processa bounces, suprime endereços ruins e conta ao cliente o que aconteceu.

É um sistema pequeno, feito para exercitar o caminho inteiro: serviços orientados a eventos em três
linguagens, garantias de entrega explícitas, protocolos de e-mail (SMTP, IMAP, POP3), observabilidade e a
esteira de infraestrutura até a Azure.

```mermaid
flowchart LR
  cliente([Cliente]) -->|X-Api-Key| nginx[Borda Nginx] --> api[API · Java]
  api --> pg[(PostgreSQL)]
  api -->|outbox| kafka{{Kafka}}
  kafka --> disp[Dispatcher · Go] -->|SMTP| smtp[Servidor de e-mail]
  disp --> my[(MySQL)]
  disp -->|resultado| kafka --> api
  worker[mailbox-worker · Python] -->|IMAP / POP3| smtp
  worker -->|bounces| kafka
  ops([Operação]) --> apache[Portal Apache] --> obs[Grafana · Prometheus · Alertmanager · Kibana]
```

## O que tem aqui

| Área | O quê | Onde |
|---|---|---|
| API | Java 25, Spring Boot 4.2: chaves de API, chaves de idempotência, máquina de estados da mensagem, outbox transacional, consumidor Kafka com DLQ | [`services/api`](services/api) |
| Dispatcher | Go 1.26: consumidor Kafka, lista de supressão no MySQL, SMTP com retentativa e backoff, deduplicação de reentregas | [`services/dispatcher`](services/dispatcher) |
| mailbox-worker | Python 3.13: sonda sintética (envio → IMAP → POP3) e processamento de bounces (DSN via IMAP) | [`services/mailbox-worker`](services/mailbox-worker) |
| Mensageria | Kafka (KRaft) local, endpoint Kafka do Event Hubs na Azure; 5 tópicos, sem criação automática | [`infra/kafka`](infra/kafka), [`docs/eventos.md`](docs/eventos.md) |
| Bancos | PostgreSQL da API, MySQL do dispatcher | [ADR 0003](docs/adr/0003-um-banco-por-servico.md) |
| Camada web | Borda Nginx (limite de taxa por chave, logs JSON) e portal de operação Apache (Basic Auth, proxy reverso, auth proxy do Grafana) | [`edge/`](edge) |
| Observabilidade | Prometheus (9 alertas com runbook), Alertmanager (e-mail por SMTP), painel do Grafana gerado por script, Filebeat → Elasticsearch → Kibana com logs ECS | [`observability/`](observability), [`docs/runbooks`](docs/runbooks) |
| Kubernetes | Kustomize com base e overlays `local` (kind) e `azure`, componente de monitoramento, NetworkPolicies, HPA, PDB | [`deploy/k8s`](deploy/k8s) |
| GitOps | ArgoCD em app-of-apps, AppProject com janela de sincronização | [`deploy/argocd`](deploy/argocd) |
| Azure | Terraform: AKS, Event Hubs, PostgreSQL/MySQL Flexible, Key Vault + Workload Identity, Communication Services (SMTP), ACR, VM de operação | [`infra/terraform/azure`](infra/terraform/azure), [`docs/azure.md`](docs/azure.md) |
| Rancher | Terraform que importa o AKS no Rancher: projeto, cotas, papéis | [`infra/terraform/rancher`](infra/terraform/rancher) |
| Gerência de configuração | Ansible (portal Apache, agente Jenkins, agente Puppet) e Puppet/OpenVox (SSH, chrony, sysctl, auditd, node_exporter) | [`infra/ansible`](infra/ansible), [`infra/puppet`](infra/puppet) |
| CI/CD | GitHub Actions, GitLab CI, Jenkins e Azure Pipelines, todos chamando os mesmos alvos do `Makefile` | [ADR 0010](docs/adr/0010-pipelines.md) |
| Scripts | Bash (e2e, teste no kind, validações) e Python (gerador do painel, sincronia de arquivos gerados) | [`scripts/`](scripts) |

## Como rodar

Requisitos: Docker com Compose, GNU Make, Bash, Python 3 e curl.

```bash
make up          # constrói as imagens e sobe tudo, esperando os health checks
make e2e         # teste de ponta a ponta contra o ambiente em execução
make up-logs     # igual ao up, mais Elasticsearch, Kibana e Filebeat
make down        # derruba e apaga os volumes
```

Enviando um e-mail:

```bash
curl -s localhost:8080/v1/messages \
  -H 'X-Api-Key: loja-demo-key' -H 'Idempotency-Key: pedido-1234' -H 'Content-Type: application/json' \
  -d '{"to":"cliente@exemplo.com.br","subject":"Seu pedido foi enviado","text":"Pedido 1234 a caminho."}'
# → 202 {"id":"…","status":"QUEUED",…}
curl -s localhost:8080/v1/messages/<id> -H 'X-Api-Key: loja-demo-key'
# → {"status":"SENT", "events":[…]}
```

| Endereço | O quê | Acesso |
|---|---|---|
| http://localhost:8080 | API pela borda Nginx | `X-Api-Key: loja-demo-key` |
| http://localhost:8090 | portal de operação (Grafana, Prometheus, Alertmanager, Kibana) | `ops` / `ops` |

As chaves e senhas de demonstração só existem no perfil `local` e no overlay local.

## Testes

| Comando | O que roda |
|---|---|
| `make test-api` | testes unitários e de integração com Testcontainers (PostgreSQL e Kafka reais) |
| `make test-dispatcher` | `gofmt`, `go vet`, testes com um servidor SMTP falso; integração com MySQL quando `MYSQL_TEST_DSN` está definido |
| `make test-worker` | `ruff` e `pytest` (leitura de DSN, sonda, publicação de bounces) |
| `make e2e` | API → outbox → Kafka → dispatcher → SMTP → `SENT`; idempotência; sonda via IMAP/POP3; bounce → `BOUNCED` → supressão → `SUPPRESSED`; limite de taxa da borda; autenticação do portal |
| `./scripts/k8s-smoke.sh` | constrói as imagens, sobe o overlay `local` num cluster kind e roda o mesmo e2e |
| `make lint-infra` | shellcheck, Kustomize + kubeconform, ansible-lint (perfil production), puppet-lint + compilação do catálogo, terraform fmt/validate |
| `make test-terraform` | `terraform test` com provedores simulados (produção, staging mais barato, entrada inválida) |
| `make test-ansible-portal` | aplica o papel do portal Apache na própria máquina duas vezes (a segunda não pode mudar nada) — só em VM ou runner descartável |

O GitHub Actions roda tudo isso a cada push.

## O que está verificado e o que não está

- **Roda de verdade no CI (GitHub Actions):** testes dos serviços, validações de infraestrutura, testes
  do Terraform com provedores simulados, o papel do portal aplicado num runner Ubuntu e o e2e completo
  no Docker Compose e no Kubernetes (kind).
- **Escrito e validado, mas não executado contra infraestrutura real:** o Terraform da Azure (testes só
  no nível do plano), o Terraform do Rancher (validate), o overlay `azure` (renderizado e validado
  contra os schemas), os manifests do ArgoCD (validados contra os schemas), o Puppet (catálogo compilado
  em `--noop`) e as definições de GitLab CI, Jenkins e Azure Pipelines. Esses pipelines chamam os
  mesmos alvos do `make` que o GitHub Actions roda.

## Documentação

- [Arquitetura](docs/arquitetura.md) — componentes, vida de uma mensagem, garantias, observabilidade
- [Contrato dos eventos](docs/eventos.md) — tópicos, payloads, deduplicação e DLQ
- [Azure](docs/azure.md) — desenho de produção, fluxo de entrega, bootstrap
- [Decisões](docs/adr) — Kafka × RabbitMQ, outbox, ao menos uma vez, Nginx/Apache, Ansible/Puppet, ArgoCD/Rancher…
- [Runbooks](docs/runbooks) — um por alerta

## Licença

[MIT](LICENSE)
