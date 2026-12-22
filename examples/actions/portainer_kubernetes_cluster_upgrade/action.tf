action "portainer_kubernetes_cluster_upgrade" "prod" {
  config {
    endpoint_id = 3
  }
}

resource "terraform_data" "upgrade_window" {
  input = var.upgrade_window

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_kubernetes_cluster_upgrade.prod]
    }
  }
}
