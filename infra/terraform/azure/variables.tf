variable "environment" {
  description = "Nome do ambiente (prod, staging)."
  type        = string
  default     = "prod"

  validation {
    condition     = contains(["prod", "staging"], var.environment)
    error_message = "environment deve ser prod ou staging."
  }
}

variable "location" {
  description = "Região da Azure."
  type        = string
  default     = "brazilsouth"
}

variable "address_space" {
  description = "Faixa da VNet. Cada subnet é derivada dela."
  type        = string
  default     = "10.40.0.0/16"
}

variable "aks_kubernetes_version" {
  description = "Versão do Kubernetes no AKS (null = padrão da região)."
  type        = string
  default     = null
}

variable "aks_system_vm_size" {
  type    = string
  default = "Standard_D2s_v5"
}

variable "aks_user_vm_size" {
  type    = string
  default = "Standard_D4s_v5"
}

variable "aks_user_node_count" {
  description = "Mínimo e máximo do autoscaler do pool de aplicação."
  type        = object({ min = number, max = number })
  default     = { min = 2, max = 6 }
}

variable "aks_admin_group_object_ids" {
  description = "Grupos do Entra ID com acesso de administrador ao AKS."
  type        = list(string)
}

variable "ops_admin_ssh_public_key" {
  description = "Chave pública SSH do usuário de administração da VM de operação."
  type        = string
}

variable "ops_ssh_allowed_cidrs" {
  description = "Origens que podem abrir SSH na VM de operação (VPN da empresa)."
  type        = list(string)
}

variable "alert_email" {
  description = "Destino dos alertas do Azure Monitor."
  type        = string
}

variable "email_domain" {
  description = "Domínio de envio verificado no Azure Communication Services."
  type        = string
  default     = "notificacoes.carteiro.dev"
}

variable "smtp_username" {
  description = "Usuário SMTP do Communication Services (criado com az communication smtp-username)."
  type        = string
  sensitive   = true
  default     = ""
}

variable "smtp_password" {
  description = "Segredo do aplicativo do Entra ID usado na autenticação SMTP."
  type        = string
  sensitive   = true
  default     = ""
}

variable "probe_mailbox_password" {
  description = "Senha IMAP/POP3 da caixa da sonda sintética."
  type        = string
  sensitive   = true
  default     = ""
}

variable "bounce_mailbox_password" {
  description = "Senha IMAP da caixa de bounces."
  type        = string
  sensitive   = true
  default     = ""
}

variable "tags" {
  type    = map(string)
  default = {}
}
