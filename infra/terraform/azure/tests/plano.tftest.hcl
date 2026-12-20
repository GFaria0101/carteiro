# terraform test com provedores simulados: valida o plano sem credenciais e sem criar nada na Azure.
mock_provider "azurerm" {
  # Valores simulados também no plan: os testes usam command = plan
  override_during = plan

  mock_data "azurerm_client_config" {
    defaults = {
      tenant_id = "00000000-0000-0000-0000-000000000001"
      object_id = "00000000-0000-0000-0000-000000000002"
    }
  }
  # IDs no formato do Azure Resource Manager: os provedores validam o formato mesmo no plano
  mock_resource "azurerm_log_analytics_workspace" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.OperationalInsights/workspaces/log-carteiro-prod"
    }
  }
  mock_resource "azurerm_subnet" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Network/virtualNetworks/vnet-carteiro-prod/subnets/snet"
    }
  }
  mock_resource "azurerm_virtual_network" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Network/virtualNetworks/vnet-carteiro-prod"
    }
  }
  mock_resource "azurerm_private_dns_zone" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Network/privateDnsZones/carteiro-prod.postgres.database.azure.com"
    }
  }
  mock_resource "azurerm_network_security_group" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Network/networkSecurityGroups/nsg-carteiro-prod-ops"
    }
  }
  mock_resource "azurerm_container_registry" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.ContainerRegistry/registries/crcarteiroprod"
    }
  }
  mock_resource "azurerm_postgresql_flexible_server" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.DBforPostgreSQL/flexibleServers/psql-carteiro-prod"
    }
  }
  mock_resource "azurerm_eventhub_namespace" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.EventHub/namespaces/evhns-carteiro-prod"
    }
  }
  mock_resource "azurerm_key_vault" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.KeyVault/vaults/kv-carteiro-prod"
    }
  }
  mock_resource "azurerm_email_communication_service" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Communication/emailServices/ecs-carteiro-prod"
    }
  }
  mock_resource "azurerm_email_communication_service_domain" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Communication/emailServices/ecs-carteiro-prod/domains/notificacoes.carteiro.dev"
    }
  }
  mock_resource "azurerm_communication_service" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Communication/communicationServices/acs-carteiro-prod"
    }
  }
  mock_resource "azurerm_monitor_action_group" {
    defaults = {
      id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Insights/actionGroups/ag-carteiro-prod-ops"
    }
  }
  mock_resource "azurerm_kubernetes_cluster" {
    defaults = {
      id              = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.ContainerService/managedClusters/aks-carteiro-prod"
      oidc_issuer_url = "https://brazilsouth.oic.prod-aks.azure.com/tenant/issuer/"
    }
  }
  mock_resource "azurerm_user_assigned_identity" {
    defaults = {
      id           = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.ManagedIdentity/userAssignedIdentities/id-carteiro-prod-workload"
      principal_id = "00000000-0000-0000-0000-000000000006"
      client_id    = "00000000-0000-0000-0000-000000000007"
    }
  }
  mock_resource "azurerm_eventhub_namespace_authorization_rule" {
    defaults = {
      primary_connection_string = "Endpoint=sb://evhns-carteiro-prod.servicebus.windows.net/;SharedAccessKeyName=carteiro-apps;SharedAccessKey=teste"
    }
  }
  mock_resource "azurerm_mysql_flexible_server" {
    defaults = {
      fqdn = "mysql-carteiro-prod.mysql.database.azure.com"
    }
  }
  mock_resource "azurerm_network_interface" {
    defaults = {
      id                 = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-carteiro-prod/providers/Microsoft.Network/networkInterfaces/nic-carteiro-prod-ops"
      private_ip_address = "10.40.19.10"
    }
  }
}

mock_provider "random" {
  override_during = plan
}

variables {
  aks_admin_group_object_ids = ["00000000-0000-0000-0000-0000000000aa"]
  ops_admin_ssh_public_key   = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAICx+fJSj49ihNmD/Q2/S6rTCSLwLDilmZJAWtolMCTlJ teste" # chave só de teste, sem par privado guardado
  ops_ssh_allowed_cidrs      = ["203.0.113.0/24"]
  alert_email                = "ops@carteiro.dev"
}

run "producao" {
  command = plan

  assert {
    condition     = azurerm_postgresql_flexible_server.main.public_network_access_enabled == false
    error_message = "PostgreSQL não pode ter acesso público"
  }

  assert {
    condition     = length(azurerm_postgresql_flexible_server.main.high_availability) == 1
    error_message = "Produção precisa de PostgreSQL com alta disponibilidade entre zonas"
  }

  assert {
    condition     = azurerm_mysql_flexible_server.main.delegated_subnet_id != null
    error_message = "MySQL deve ficar numa subnet delegada (rede privada)"
  }

  assert {
    condition     = azurerm_eventhub.topics["email.outbound"].partition_count == 6
    error_message = "email.outbound precisa de 6 partições, como no Compose"
  }

  assert {
    condition     = toset(keys(azurerm_eventhub.topics)) == toset(["email.outbound", "email.delivery", "email.bounce", "email.outbound.dlq", "email.delivery.dlq"])
    error_message = "Os event hubs devem ser os mesmos tópicos de infra/kafka/create-topics.sh"
  }

  assert {
    condition     = azurerm_eventhub_namespace_authorization_rule.apps.manage == false
    error_message = "A credencial dos serviços não deve ter permissão Manage"
  }

  assert {
    condition     = azurerm_kubernetes_cluster.main.local_account_disabled && azurerm_kubernetes_cluster.main.workload_identity_enabled
    error_message = "AKS sem conta local e com Workload Identity"
  }

  assert {
    condition     = azurerm_kubernetes_cluster.main.network_profile[0].network_policy == "cilium"
    error_message = "NetworkPolicies do Carteiro exigem um plugin que as aplique"
  }

  assert {
    condition     = azurerm_federated_identity_credential.workload.subject == "system:serviceaccount:carteiro:carteiro"
    error_message = "A identidade federada deve apontar para a ServiceAccount do Carteiro"
  }

  assert {
    condition     = azurerm_container_registry.main.admin_enabled == false
    error_message = "ACR sem usuário admin: os nós usam AcrPull"
  }

  assert {
    condition     = contains(keys(azurerm_key_vault_secret.app), "mysql-dsn") && contains(keys(azurerm_key_vault_secret.app), "eventhubs-jaas-config")
    error_message = "Segredos esperados pelo SecretProviderClass não foram criados"
  }

  assert {
    condition     = azurerm_linux_virtual_machine.ops.disable_password_authentication
    error_message = "VM de operação só com chave SSH"
  }
}

run "staging_mais_barato" {
  command = plan

  variables {
    environment = "staging"
  }

  assert {
    condition     = length(azurerm_postgresql_flexible_server.main.high_availability) == 0
    error_message = "Staging não precisa de HA"
  }

  assert {
    condition     = azurerm_kubernetes_cluster.main.sku_tier == "Free"
    error_message = "Staging usa o plano Free do AKS"
  }
}

run "ambiente_invalido" {
  command = plan

  variables {
    environment = "dev"
  }

  expect_failures = [var.environment]
}
