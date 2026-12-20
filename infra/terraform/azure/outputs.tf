output "resource_group" {
  value = azurerm_resource_group.main.name
}

output "aks_name" {
  value = azurerm_kubernetes_cluster.main.name
}

output "acr_login_server" {
  value = azurerm_container_registry.main.login_server
}

output "workload_identity_client_id" {
  description = "Vai na anotação da ServiceAccount e no SecretProviderClass (deploy/k8s/overlays/azure)."
  value       = azurerm_user_assigned_identity.workload.client_id
}

output "tenant_id" {
  value = data.azurerm_client_config.current.tenant_id
}

output "key_vault_name" {
  value = azurerm_key_vault.main.name
}

output "postgres_fqdn" {
  value = azurerm_postgresql_flexible_server.main.fqdn
}

output "mysql_fqdn" {
  value = azurerm_mysql_flexible_server.main.fqdn
}

output "kafka_bootstrap" {
  description = "Endpoint Kafka do Event Hubs."
  value       = "${azurerm_eventhub_namespace.main.name}.servicebus.windows.net:9093"
}

output "ops_vm_private_ip" {
  value = azurerm_network_interface.ops.private_ip_address
}

output "email_domain_verification_records" {
  description = "Registros DNS para verificar o domínio de envio (SPF, DKIM, DKIM2, Domain)."
  value       = azurerm_email_communication_service_domain.main.verification_records
}
