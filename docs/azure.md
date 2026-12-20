# Produção na Azure

> **Estado:** o Terraform é validado e testado no CI (`terraform validate` e `terraform test` com
> provedores simulados), e os manifests do overlay `azure` são renderizados e validados contra os schemas
> do Kubernetes. Nada disso foi aplicado numa assinatura real: os nomes, SKUs e faixas de IP são o
> desenho, não um ambiente em execução.

## Visão geral

```mermaid
flowchart TB
  subgraph vnet[VNet 10.40.0.0/16]
    subgraph aks[AKS]
      edge[edge / Nginx<br/>LB interno] --> api & worker
      api --> disp[dispatcher]
      argocd[ArgoCD] -.-> api & disp & worker
      kps[kube-prometheus-stack]
    end
    vm[VM de operação<br/>Apache + agente Jenkins<br/>Ansible + Puppet]
    pg[(PostgreSQL Flexible)]
    my[(MySQL Flexible)]
    pe[Private Endpoint<br/>Key Vault]
  end
  api --> pg
  disp --> my
  api & disp & worker --> eh[Event Hubs<br/>endpoint Kafka]
  disp --> acs[Communication Services<br/>SMTP]
  vm --> kps
  rancher[Rancher] -.->|importa e governa| aks
  gitlab[GitLab CI] -->|imagens| acr[ACR]
  gitlab -->|commit da tag| git[(Repositório)]
  git --> argocd
  ado[Azure Pipelines] -->|terraform apply| vnet
```

| Peça | Recurso | Observação |
|---|---|---|
| Kubernetes | AKS (tier Standard), pool de sistema D2s_v5 e pool de usuário D4s_v5 com autoscaling 2–6 | Azure CNI Overlay, OIDC issuer e Workload Identity, identidades pré-criadas |
| Kafka | Event Hubs Standard, endpoint Kafka (9093, SASL_SSL) | um event hub por tópico, consumer groups para dispatcher e API |
| PostgreSQL | Flexible Server, GP D2ds_v5 em prod, subnet delegada, DNS privado | TLS obrigatório |
| MySQL | Flexible Server, GP D2ds_v4 em prod, subnet delegada, DNS privado | TLS obrigatório |
| SMTP | Azure Communication Services Email, domínio próprio | `smtp.azurecomm.net:587`, STARTTLS |
| Segredos | Key Vault com RBAC e Private Endpoint | montados nos pods pelo CSI driver |
| Imagens | Azure Container Registry | o kubelet tem `AcrPull` |
| VM de operação | Ubuntu 24.04, sem IP público para HTTP | SSH só das faixas em `ops_ssh_allowed_cidrs` |
| Logs da plataforma | Log Analytics | diagnóstico do AKS; os logs da aplicação vão para o Elasticsearch |
| Alertas da plataforma | Azure Monitor (CPU do PostgreSQL, requisições limitadas no Event Hubs) | complementam os alertas do Prometheus |

## Diferenças em relação ao Compose

- **Event Hubs não é Kafka inteiro.** Não há produtor idempotente nem transações, então
  `KAFKA_ENABLE_IDEMPOTENCE=false` no overlay. Nada no Carteiro depende disso: a deduplicação é feita
  pelos consumidores ([ADR 0008](adr/0008-event-hubs-como-kafka.md)). A autenticação usa
  `$ConnectionString` como usuário SASL e a connection string como senha.
- **Caixas IMAP/POP3.** O Communication Services só envia. A sonda e os bounces leem caixas num servidor
  IMAP/POP3 com TLS (`MAIL_HOST`, portas 993/995). O envelope (`bounces@notificacoes…`) aponta para a
  caixa de bounces.
- **Segredos.** Nenhum segredo fica no Git. O `SecretProviderClass` lê do Key Vault com a identidade
  federada à ServiceAccount `carteiro/carteiro` e sincroniza para um `Secret` do Kubernetes, consumido pelos Deployments.
- **Borda.** O Service `edge` vira um load balancer interno na subnet de ingresso; a publicação para fora
  (Application Gateway ou Front Door com WAF) fica fora deste repositório.

## Fluxo de entrega

1. Uma tag `vX.Y.Z` no GitLab roda o pipeline completo, publica as imagens no ACR e libera o job manual
   `deploy:azure`.
2. O job roda `ci/bump-image-tag.sh X.Y.Z` e faz commit em `deploy/k8s/overlays/azure`.
3. O ArgoCD (app-of-apps em `deploy/argocd/`) vê o commit e sincroniza. A janela de sincronização do
   `AppProject` bloqueia a sincronização automática no pico de envio do fim do mês.
4. Rollback é `git revert` do commit da tag ([ADR 0009](adr/0009-argocd-e-rancher.md)).

A infraestrutura segue outro caminho: alterações em `infra/terraform/azure` rodam o Azure Pipelines,
que faz `plan` em PR e na main, e `apply` do plano salvo depois da aprovação no environment
`carteiro-producao`.

## Bootstrap (uma vez por assinatura)

```bash
# Estado remoto do Terraform
az group create -n rg-carteiro-tfstate -l brazilsouth
az storage account create -n stcarteirotfstate -g rg-carteiro-tfstate --sku Standard_ZRS \
  --min-tls-version TLS1_2 --allow-blob-public-access false
az storage container create -n tfstate --account-name stcarteirotfstate --auth-mode login

# Primeiro apply (depois disso, só pelo Azure Pipelines)
cd infra/terraform/azure
cp backend.hcl.example backend.hcl && cp prod.tfvars.example prod.tfvars   # ajustar
terraform init -backend-config=backend.hcl
terraform apply -var-file=prod.tfvars

# ArgoCD e a aplicação raiz
az aks get-credentials -g rg-carteiro-prod -n aks-carteiro-prod
helm upgrade --install argocd argo/argo-cd -n argocd --create-namespace -f deploy/argocd/install/values.yaml
kubectl apply -f deploy/argocd/project.yaml -f deploy/argocd/root.yaml

# Registro no Rancher
cd ../rancher && terraform init && terraform apply

# VM de operação
cd ../../ansible && ansible-playbook -i inventories/azure/hosts.yml site.yml --ask-vault-pass
```

## Custos e o ambiente de staging

`environment = "staging"` troca os bancos para Burstable B1ms e reduz o pool de usuário; o teste
`staging_mais_barato` em `infra/terraform/azure/tests/plano.tftest.hcl` confere isso no plano.
