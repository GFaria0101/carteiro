# 0006 — Nginx na borda, Apache no portal de operação

**Status:** aceita · dezembro de 2026

## Contexto

Dois tipos de tráfego HTTP entram no sistema:

- **Clientes da API:** muitas requisições pequenas, precisam de limite de taxa por chave e não devem ver
  nada além de `/v1/`.
- **Pessoas da operação:** poucas requisições, precisam de login e de acesso a quatro ferramentas
  (Grafana, Prometheus, Alertmanager, Kibana) num endereço só, com o usuário repassado ao Grafana.

## Decisão

- **Nginx na borda da API.** `limit_req` com a zona indexada pelo cabeçalho `X-Api-Key`, log em JSON
  (ECS), `404` para qualquer caminho fora de `/v1/` e `/healthz`, `stub_status` numa porta interna. A
  configuração é um template (`envsubst`) e a mesma cópia é usada no Compose e no Kubernetes.
- **Apache no portal de operação.** `mod_auth_basic` com htpasswd (bcrypt), `mod_proxy` para as quatro
  ferramentas, `RequestHeader set X-WEBAUTH-USER` com o usuário autenticado para o *auth proxy* do
  Grafana, e o cabeçalho vindo do cliente é sempre sobrescrito. Na Azure, roda na VM de operação,
  configurado pelo Ansible.

## Por que não um só

Daria para fazer tudo com um. Separei porque as falhas e as mudanças são independentes: mexer no login
do portal não pode derrubar a API, e um pico de clientes não pode deixar a operação sem painel no meio de
um incidente. Os dois têm exporter no Prometheus e entram no alerta `AlvoFora`.

## Consequências

- Um teste no e2e confere que mandar `X-WEBAUTH-USER` sem credenciais continua dando `401`.
- Trocar Basic Auth por OIDC (Entra ID) no portal é uma mudança só no Apache (`mod_auth_openidc`).
