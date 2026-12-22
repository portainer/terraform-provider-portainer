resource "portainer_backup_azure_settings" "nightly" {
  auth_method          = "servicePrincipalSecret"
  storage_account_name = "acmebackups"
  container_name       = "portainer"

  tenant_id     = var.azure_tenant_id
  client_id     = var.azure_client_id
  client_secret = var.azure_client_secret

  cron_rule = "0 2 * * *"
  password  = var.backup_archive_password
}
