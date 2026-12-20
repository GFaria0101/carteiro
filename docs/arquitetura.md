# Arquitetura

O Carteiro recebe pedidos de e-mail transacional (confirmação de pedido, redefinição de senha) por uma
API HTTP, entrega por SMTP e acompanha o que aconteceu depois: aceite do servidor, bounce, supressão. O
objetivo do projeto é exercitar, num sistema pequeno mas completo, mensageria com garantias explícitas,
protocolos de e-mail, observabilidade e a esteira de infraestrutura até a Azure.

## Componentes

```mermaid
flowchart LR
  cliente([Sistema cliente]) -->|HTTPS + X-Api-Key| nginx[Nginx<br/>borda]
  nginx --> api[API<br/>Java / Spring Boot]
  api -->|mensagens, outbox| pg[(PostgreSQL)]
  api -->|outbox relay| k1{{email.outbound}}
  k1 --> disp[Dispatcher<br/>Go]
  disp -->|supressão, entregas| my[(MySQL)]
  disp -->|SMTP| smtp[Servidor SMTP]
  disp --> k2{{email.delivery}}
  k2 --> api
  smtp -.->|DSN| caixa[(Caixa bounces@)]
  worker[mailbox-worker<br/>Python] -->|IMAP| caixa
  worker --> k3{{email.bounce}}
  k3 --> disp
  worker -->|sonda: envia pela borda| nginx
  worker -->|sonda: IMAP + POP3| caixa2[(Caixa sonda@)]
  ops([Operação]) -->|Basic Auth| apache[Apache<br/>portal]
  apache --> graf[Grafana] & prom[Prometheus] & am[Alertmanager] & kib[Kibana]
```

| Componente | Linguagem / produto | Responsabilidade | Dados |
|---|---|---|---|
| Borda | Nginx | TLS (na Azure), limite de taxa por chave de API, log ECS, só expõe `/v1/` e `/healthz` | — |
| API | Java 25, Spring Boot 4.2 | autenticação, validação, idempotência, estado da mensagem, outbox | PostgreSQL |
| Dispatcher | Go 1.26 | consome pedidos, aplica supressão, fala SMTP, tenta de novo, publica resultado | MySQL |
| mailbox-worker | Python 3.13 | sonda sintética (SMTP → IMAP → POP3) e leitura de bounces por IMAP | — |
| Portal de operação | Apache httpd | ponto único, autenticado, para Grafana, Prometheus, Alertmanager e Kibana | — |
| Observabilidade | Prometheus, Alertmanager, Grafana, Filebeat, Elasticsearch, Kibana | métricas, alertas por e-mail, painéis, busca de logs | — |

Cada banco tem um dono só: o PostgreSQL é da API, o MySQL é do dispatcher
([ADR 0003](adr/0003-um-banco-por-servico.md)). Ninguém lê o banco do outro; o que precisa ser
compartilhado passa por evento ([eventos.md](eventos.md)).

## Caminho de uma mensagem

1. `POST /v1/messages` com `X-Api-Key` e `Idempotency-Key`. A borda limita a taxa por chave (`429`).
2. A API valida (sem CR/LF em assunto e destinatário), grava `message` (`QUEUED`), `message_event` e a
   linha da `outbox` numa transação só e responde `202`. A mesma chave com o mesmo corpo devolve `200`
   e `Idempotent-Replayed: true`; com outro corpo, `422 IDEMPOTENCY_KEY_REUSED`.
3. O `OutboxRelay` lê lotes com `FOR UPDATE SKIP LOCKED`, publica em `email.outbound` e só marca como
   publicado depois do *ack* do Kafka ([ADR 0002](adr/0002-outbox-transacional.md)). Com o Kafka fora, a
   API continua aceitando pedidos e a outbox acumula (alerta `OutboxAcumulando`).
4. O dispatcher abre o registro em `delivery`. Se já tem estado final, é reentrega: só republica o
   resultado. Se o destinatário está em `suppression`, publica `SUPPRESSED` sem enviar.
5. Envia por SMTP com `X-Carteiro-Id` e envelope `bounces@`. `2xx` → `SENT`; `5xx` → `FAILED`; falha
   temporária → nova tentativa com backoff exponencial (500 ms, 1 s, 2 s… até 30 s, 5 tentativas).
6. A API consome `email.delivery`, grava o `eventId` em `processed_event` e muda o estado só se a
   transição for válida.
7. Se depois chega um DSN de falha permanente, o mailbox-worker publica em `email.bounce`, o dispatcher
   suprime o endereço e publica `BOUNCED`. O próximo envio para ele vira `SUPPRESSED`.

## Garantias e o que elas custam

- **Nenhum pedido aceito se perde**: se a API respondeu `202`, o evento está no PostgreSQL e vai chegar ao
  Kafka cedo ou tarde.
- **Entrega ao menos uma vez**: o dispatcher deduplica por `messageId`, mas existe uma janela em que o
  e-mail sai e o processo cai antes de gravar `SENT`. Nesse caso, o destinatário pode receber duas vezes.
  É uma escolha consciente: perder um e-mail de redefinição de senha é pior que duplicar
  ([ADR 0004](adr/0004-pelo-menos-uma-vez.md)).
- **Ordem por mensagem**: a chave de todos os eventos é o `messageId`.

## Sonda sintética

A cada `PROBE_INTERVAL` o mailbox-worker manda uma mensagem de verdade pela borda (com a chave
`probe-demo-key`), espera ela aparecer na caixa `sonda@` por IMAP, apaga por POP3 e confere pela API que
o estado virou `SENT`. Mede o tempo total (`carteiro_probe_e2e_seconds`) e publica
`carteiro_probe_protocol_up{protocol="smtp|imap|pop3|api"}`. É o sinal de saúde mais honesto do sistema:
testa a mesma trilha que um cliente usa.

## Observabilidade

- **Métricas**: API (Micrometer), dispatcher (client_golang), mailbox-worker (prometheus-client), Kafka
  (kafka-exporter), Nginx (stub_status + exporter), Apache (mod_status + exporter). Nove regras de alerta
  em `observability/prometheus/rules/`, cada uma com runbook em [runbooks/](runbooks/).
- **Alertas**: Alertmanager manda e-mail por SMTP para `ops@` (no Compose, a caixa do GreenMail).
- **Painel**: `observability/grafana/dashboards/carteiro.json`, gerado por `scripts/gen_dashboard.py`
  (o CI falha se o JSON estiver diferente do gerador).
- **Logs**: todos os serviços escrevem JSON no formato ECS (`service.name`, `log.level`, `@timestamp`,
  `carteiro.message_id`). O Filebeat lê os logs dos contêineres e manda para o Elasticsearch; no Kibana, a
  data view `carteiro-logs` já vem criada. Buscar por `carteiro.message_id` mostra a vida inteira de uma
  mensagem atravessando os três serviços.

## Ambientes

| | Compose (dev) | kind (CI) | Azure (produção) |
|---|---|---|---|
| Kafka | apache/kafka (KRaft) | StatefulSet | Event Hubs (endpoint Kafka) |
| PostgreSQL / MySQL | contêineres | StatefulSets | Flexible Servers, rede privada |
| SMTP / IMAP / POP3 | GreenMail | GreenMail | Azure Communication Services (SMTP) + caixa com TLS |
| Deploy | `make up` | `scripts/k8s-smoke.sh` | ArgoCD a partir do Git |
| Segredos | variáveis de desenvolvimento no Compose | secretGenerator | Key Vault + CSI + Workload Identity |

Detalhes da Azure em [azure.md](azure.md).
