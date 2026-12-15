output "vm_public_ip" {
  description = "Alamat IPv4 Publik Server Target Hasil Provisi Terraform"
  value       = azurerm_linux_virtual_machine.vm.public_ip_address
}

output "ssh_connection_command" {
  value = "ssh -i ~/.ssh/mk40_iac_key ${var.admin_username}@${azurerm_linux_virtual_machine.vm.public_ip_address}"
}

# Otomatis membangkitkan file inventory Ansible dari IP Publik hasil Terraform
resource "local_file" "ansible_inventory" {
  content  = <<-EOT
    [target_servers]
    ${azurerm_linux_virtual_machine.vm.public_ip_address} ansible_user=${var.admin_username} ansible_ssh_private_key_file=~/.ssh/mk40_iac_key
  EOT
  filename = "${path.module}/../ansible/inventory.ini"
}
