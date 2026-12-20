resource "azurerm_key_vault" "main" {
  name                          = "kv-${local.name}"
  location                      = azurerm_resource_group.main.location
  resource_group_name           = azurerm_resource_group.main.name
  tenant_id                     = data.azurerm_client_config.current.tenant_id
  sku_name                      = "standard"
  rbac_authorization_enabled    = true
  purge_protection_enabled      = var.environment == "prod"
  soft_delete_retention_days    = 30
  public_network_access_enabled = true # o pipeline grava os segredos; leitura só pela identidade dos pods
  tags                          = local.tags

  network_acls {
    default_action = "Allow"
    bypass         = "AzureServices"
  }
}

# Quem aplica o Terraform grava os segredos
resource "azurerm_role_assignment" "kv_deployer" {
  scope                = azurerm_key_vault.main.id
  role_definition_name = "Key Vault Secrets Officer"
  principal_id         = data.azurerm_client_config.current.object_id
}

# Os pods do Carteiro só leem
resource "azurerm_role_assignment" "kv_workload" {
  scope                = azurerm_key_vault.main.id
  role_definition_name = "Key Vault Secrets User"
  principal_id         = azurerm_user_assigned_identity.workload.principal_id
}

resource "random_password" "probe_api_key" {
  length  = 40
  special = false
}

locals {
  eventhubs_connection_string = azurerm_eventhub_namespace_authorization_rule.apps.primary_connection_string

  secrets = {
    "db-password"                 = random_password.postgres.result
    "mysql-dsn"                   = "carteiro_admin:${random_password.mysql.result}@tcp(${azurerm_mysql_flexible_server.main.fqdn}:3306)/dispatcher?tls=true"
    "eventhubs-connection-string" = local.eventhubs_connection_string
    # Formato esperado pelo cliente Java (Spring Kafka) para o Event Hubs
    "eventhubs-jaas-config"   = "org.apache.kafka.common.security.plain.PlainLoginModule required username=\"$ConnectionString\" password=\"${local.eventhubs_connection_string}\";"
    "probe-api-key"           = "ck_${random_password.probe_api_key.result}"
    "smtp-username"           = var.smtp_username
    "smtp-password"           = var.smtp_password
    "probe-mailbox-password"  = var.probe_mailbox_password
    "bounce-mailbox-password" = var.bounce_mailbox_password
  }
}

resource "azurerm_key_vault_secret" "app" {
  for_each = nonsensitive(toset(keys(local.secrets)))

  name         = each.key
  value        = local.secrets[each.key]
  key_vault_id = azurerm_key_vault.main.id
  content_type = "text/plain"

  depends_on = [azurerm_role_assignment.kv_deployer]
}
