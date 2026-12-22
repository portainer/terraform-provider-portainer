action "portainer_kubernetes_node_drain" "worker1" {
  config {
    environment_id  = 1
    node_name       = "worker-1"
    timeout_seconds = 300
  }
}

resource "terraform_data" "maintenance" {
  input = var.maintenance_window

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_kubernetes_node_drain.worker1]
    }
  }
}
