action "portainer_helm_rollback" "web" {
  config {
    endpoint_id  = 1
    release_name = "web"
    namespace    = "shop"
    wait         = true
  }
}

resource "terraform_data" "rollback" {
  input = var.rollback_requested

  lifecycle {
    action_trigger {
      events    = [after_update]
      condition = var.rollback_requested
      actions   = [action.portainer_helm_rollback.web]
    }
  }
}
