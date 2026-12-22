action "portainer_backup" "before_upgrade" {
  config {
    output_path = "portainer-backup.tar.gz"
    password    = var.backup_password
  }
}

# Back Portainer up before the Helm release that runs it is upgraded.
resource "helm_release" "portainer" {
  # ...

  lifecycle {
    action_trigger {
      events  = [before_update]
      actions = [action.portainer_backup.before_upgrade]
    }
  }
}
