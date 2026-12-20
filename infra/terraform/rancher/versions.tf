terraform {
  required_version = ">= 1.9"

  required_providers {
    rancher2 = {
      source  = "rancher/rancher2"
      version = "~> 8.0"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.38"
    }
    http = {
      source  = "hashicorp/http"
      version = "~> 3.5"
    }
  }

  backend "azurerm" {}
}

provider "rancher2" {
  api_url   = var.rancher_url
  token_key = var.rancher_token
}

# Acesso ao AKS com as credenciais do Entra ID de quem aplica (kubelogin), não com conta local
provider "kubernetes" {
  config_path    = var.kubeconfig_path
  config_context = var.kubeconfig_context
}
