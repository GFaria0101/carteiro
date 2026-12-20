variable "rancher_url" {
  description = "URL da API do Rancher (ex.: https://rancher.interno.carteiro.dev)."
  type        = string
}

variable "rancher_token" {
  description = "Token de API do Rancher com permissão para importar clusters."
  type        = string
  sensitive   = true
}

variable "cluster_name" {
  description = "Nome do cluster no Rancher."
  type        = string
  default     = "aks-carteiro-prod"
}

variable "kubeconfig_path" {
  type    = string
  default = "~/.kube/config"
}

variable "kubeconfig_context" {
  description = "Contexto do kubeconfig que aponta para o AKS criado em infra/terraform/azure."
  type        = string
  default     = "aks-carteiro-prod"
}

variable "ops_group" {
  description = "Grupo do Entra ID (principal do Rancher) com acesso de operação ao projeto."
  type        = string
  default     = "azuread_group://00000000-0000-0000-0000-000000000000"
}

variable "dev_group" {
  description = "Grupo com acesso somente leitura ao projeto."
  type        = string
  default     = "azuread_group://00000000-0000-0000-0000-000000000001"
}
