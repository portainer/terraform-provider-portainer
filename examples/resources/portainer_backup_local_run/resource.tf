resource "portainer_backup_local_run" "before_upgrade" {
  triggers = {
    version = var.portainer_version
  }
}
