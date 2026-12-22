resource "portainer_backup_azure_execute" "adhoc" {
  auth_method          = "storageAccountKey"
  storage_account_name = "acmebackups"
  container_name       = "portainer"
  storage_account_key  = var.azure_storage_key

  triggers = {
    before_upgrade = var.portainer_version
  }
}
