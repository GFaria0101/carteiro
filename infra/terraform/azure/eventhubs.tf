# Kafka gerenciado: o Event Hubs expõe o protocolo Kafka na porta 9093 (SASL_SSL). Os serviços usam o
# mesmo código do Compose; só a configuração de conexão muda.
resource "azurerm_eventhub_namespace" "main" {
  name                          = "evhns-${local.name}"
  location                      = azurerm_resource_group.main.location
  resource_group_name           = azurerm_resource_group.main.name
  sku                           = "Standard"
  capacity                      = var.environment == "prod" ? 2 : 1
  auto_inflate_enabled          = var.environment == "prod"
  maximum_throughput_units      = var.environment == "prod" ? 8 : 0
  public_network_access_enabled = false
  minimum_tls_version           = "1.2"
  local_authentication_enabled  = true
  tags                          = local.tags
}

resource "azurerm_eventhub" "topics" {
  for_each = local.topics

  name              = each.key
  namespace_id      = azurerm_eventhub_namespace.main.id
  partition_count   = each.value.partitions
  message_retention = each.value.retention_days
}

resource "azurerm_eventhub_consumer_group" "groups" {
  for_each = local.consumer_groups

  name                = each.key
  namespace_name      = azurerm_eventhub_namespace.main.name
  eventhub_name       = azurerm_eventhub.topics[each.value].name
  resource_group_name = azurerm_resource_group.main.name
}

# Regra só com envio e leitura, para os serviços (sem Manage)
resource "azurerm_eventhub_namespace_authorization_rule" "apps" {
  name                = "carteiro-apps"
  namespace_name      = azurerm_eventhub_namespace.main.name
  resource_group_name = azurerm_resource_group.main.name
  listen              = true
  send                = true
  manage              = false
}

resource "azurerm_private_endpoint" "eventhubs" {
  name                = "pe-${local.name}-evhns"
  location            = azurerm_resource_group.main.location
  resource_group_name = azurerm_resource_group.main.name
  subnet_id           = azurerm_subnet.endpoints.id
  tags                = local.tags

  private_service_connection {
    name                           = "eventhubs"
    private_connection_resource_id = azurerm_eventhub_namespace.main.id
    subresource_names              = ["namespace"]
    is_manual_connection           = false
  }

  private_dns_zone_group {
    name                 = "eventhubs"
    private_dns_zone_ids = [azurerm_private_dns_zone.eventhubs.id]
  }
}
