# VM de operação: portal Apache (Grafana, Prometheus, Kibana atrás de login), agente do Jenkins e
# nó gerenciado pelo Puppet. A configuração dentro da VM é do Ansible (infra/ansible) e do Puppet
# (infra/puppet); aqui só a máquina.
resource "azurerm_network_interface" "ops" {
  name                = "nic-${local.name}-ops"
  location            = azurerm_resource_group.main.location
  resource_group_name = azurerm_resource_group.main.name
  tags                = local.tags

  ip_configuration {
    name                          = "internal"
    subnet_id                     = azurerm_subnet.ops.id
    private_ip_address_allocation = "Static"
    private_ip_address            = cidrhost(local.subnets.ops, 10)
  }
}

resource "azurerm_linux_virtual_machine" "ops" {
  name                            = "vm-${local.name}-ops"
  location                        = azurerm_resource_group.main.location
  resource_group_name             = azurerm_resource_group.main.name
  size                            = "Standard_B2ms"
  admin_username                  = "carteiro"
  disable_password_authentication = true
  network_interface_ids           = [azurerm_network_interface.ops.id]
  patch_mode                      = "AutomaticByPlatform"
  zone                            = "1"
  tags                            = merge(local.tags, { role = "ops", ansible-group = "ops", puppet-role = "ops" })

  admin_ssh_key {
    username   = "carteiro"
    public_key = var.ops_admin_ssh_public_key
  }

  os_disk {
    caching              = "ReadWrite"
    storage_account_type = "Premium_LRS"
    disk_size_gb         = 64
  }

  source_image_reference {
    publisher = "Canonical"
    offer     = "ubuntu-24_04-lts"
    sku       = "server"
    version   = "latest"
  }

  identity {
    type = "SystemAssigned"
  }

  boot_diagnostics {}
}
