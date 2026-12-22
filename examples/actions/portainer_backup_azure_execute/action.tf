action "portainer_backup_azure_execute" "now" {
  config {
    auth_method          = "storageAccountKey"
    storage_account_name = "portainerbackups"
    container_name       = "backups"
    storage_account_key  = var.storage_account_key
    password             = var.backup_password
  }
}

resource "terraform_data" "release" {
  input = var.release

  lifecycle {
    action_trigger {
      events  = [before_update]
      actions = [action.portainer_backup_azure_execute.now]
    }
  }
}
