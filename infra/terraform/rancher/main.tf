# O AKS é criado pelo Terraform da Azure e importado aqui no Rancher, que passa a ser o painel de
# operação: acesso por grupo, visão de workloads, logs de pods e shell sem distribuir kubeconfig.
# O que roda no cluster continua sendo entregue pelo ArgoCD (ADR 0009): o Rancher não faz deploy.
resource "rancher2_cluster" "aks" {
  name        = var.cluster_name
  description = "AKS de produção do Carteiro (importado)"
  labels = {
    project     = "carteiro"
    environment = "prod"
    provider    = "aks"
  }
}

# Manifesto de registro do agente do Rancher (cattle-cluster-agent) aplicado no AKS
data "http" "registration" {
  url = rancher2_cluster.aks.cluster_registration_token[0].manifest_url
}

locals {
  registration_docs = [
    for doc in split("\n---\n", data.http.registration.response_body) :
    yamldecode(doc) if trimspace(doc) != "" && can(yamldecode(doc))
  ]
}

resource "kubernetes_manifest" "registration" {
  for_each = {
    for doc in local.registration_docs :
    "${doc.kind}/${try(doc.metadata.namespace, "_")}/${doc.metadata.name}" => doc
  }
  manifest = each.value

  field_manager {
    force_conflicts = true
  }
}

resource "rancher2_project" "carteiro" {
  name        = "carteiro"
  cluster_id  = rancher2_cluster.aks.id
  description = "Plataforma de e-mails transacionais"

  resource_quota {
    project_limit {
      limits_cpu       = "16000m"
      limits_memory    = "32Gi"
      requests_storage = "200Gi"
    }
    namespace_default_limit {
      limits_cpu       = "8000m"
      limits_memory    = "16Gi"
      requests_storage = "100Gi"
    }
  }

  container_resource_limit {
    limits_cpu      = "1000m"
    limits_memory   = "1Gi"
    requests_cpu    = "100m"
    requests_memory = "128Mi"
  }
}

# Operação: gerencia workloads do projeto (reiniciar, escalar, ver logs, shell)
resource "rancher2_project_role_template_binding" "ops" {
  name               = "carteiro-ops"
  project_id         = rancher2_project.carteiro.id
  role_template_id   = "project-member"
  group_principal_id = var.ops_group
}

# Desenvolvimento: somente leitura
resource "rancher2_project_role_template_binding" "dev" {
  name               = "carteiro-dev"
  project_id         = rancher2_project.carteiro.id
  role_template_id   = "read-only"
  group_principal_id = var.dev_group
}

# Os namespaces são criados pelo ArgoCD; aqui só entram no projeto do Rancher (anotação).
resource "kubernetes_annotations" "namespaces" {
  for_each = toset(["carteiro", "monitoring"])

  api_version = "v1"
  kind        = "Namespace"
  metadata {
    name = each.key
  }
  annotations = {
    "field.cattle.io/projectId" = rancher2_project.carteiro.id
  }

  depends_on = [kubernetes_manifest.registration]
}
