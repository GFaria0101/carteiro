locals {
  name = "carteiro-${var.environment}"
  # Nomes globais sem hífen (ACR, Key Vault têm regras próprias)
  compact = "carteiro${var.environment}"

  tags = merge({
    project     = "carteiro"
    environment = var.environment
    managed-by  = "terraform"
  }, var.tags)

  subnets = {
    aks       = cidrsubnet(var.address_space, 4, 0) # /20 para nós e pods (overlay)
    ingress   = cidrsubnet(var.address_space, 8, 16)
    postgres  = cidrsubnet(var.address_space, 8, 17)
    mysql     = cidrsubnet(var.address_space, 8, 18)
    ops       = cidrsubnet(var.address_space, 8, 19)
    endpoints = cidrsubnet(var.address_space, 8, 20)
  }

  # Tópicos do Carteiro: no Event Hubs cada tópico Kafka é um event hub
  topics = {
    "email.outbound"     = { partitions = 6, retention_days = 7 }
    "email.delivery"     = { partitions = 3, retention_days = 7 }
    "email.bounce"       = { partitions = 1, retention_days = 7 }
    "email.outbound.dlq" = { partitions = 1, retention_days = 7 }
    "email.delivery.dlq" = { partitions = 1, retention_days = 7 }
  }

  consumer_groups = {
    "carteiro-dispatcher"         = "email.outbound"
    "carteiro-dispatcher-bounces" = "email.bounce"
    "carteiro-api"                = "email.delivery"
  }
}

data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "main" {
  name     = "rg-${local.name}"
  location = var.location
  tags     = local.tags
}

resource "azurerm_log_analytics_workspace" "main" {
  name                = "log-${local.name}"
  location            = azurerm_resource_group.main.location
  resource_group_name = azurerm_resource_group.main.name
  sku                 = "PerGB2018"
  retention_in_days   = 30
  tags                = local.tags
}
