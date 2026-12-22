action "portainer_kubernetes_deployment_rollback" "web" {
  config {
    environment_id  = 1
    namespace       = "shop"
    deployment_name = "web"
  }
}

resource "terraform_data" "rollback" {
  input = var.rollback_requested

  lifecycle {
    action_trigger {
      events    = [after_update]
      condition = var.rollback_requested
      actions   = [action.portainer_kubernetes_deployment_rollback.web]
    }
  }
}
