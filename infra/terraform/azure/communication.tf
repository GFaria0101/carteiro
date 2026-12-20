# Envio de e-mail pela Azure: Communication Services com domínio próprio. O dispatcher fala SMTP
# com smtp.azurecomm.net:587 (STARTTLS + AUTH). Os registros DNS (SPF, DKIM) que a Azure pede para
# verificar o domínio ficam nas saídas e são criados no provedor de DNS do domínio.
resource "azurerm_email_communication_service" "main" {
  name                = "ecs-${local.name}"
  resource_group_name = azurerm_resource_group.main.name
  data_location       = "Brazil"
  tags                = local.tags
}

resource "azurerm_email_communication_service_domain" "main" {
  name                             = var.email_domain
  email_service_id                 = azurerm_email_communication_service.main.id
  domain_management                = "CustomerManaged"
  user_engagement_tracking_enabled = false
  tags                             = local.tags
}

resource "azurerm_communication_service" "main" {
  name                = "acs-${local.name}"
  resource_group_name = azurerm_resource_group.main.name
  data_location       = "Brazil"
  tags                = local.tags
}

resource "azurerm_communication_service_email_domain_association" "main" {
  communication_service_id = azurerm_communication_service.main.id
  email_service_domain_id  = azurerm_email_communication_service_domain.main.id
}
