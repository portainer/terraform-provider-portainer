action "portainer_kubernetes_deployment_scale" "down" {
  config {
    environment_id  = 1
    namespace       = "shop"
    deployment_name = "web"
    replicas        = 0
  }
}

resource "terraform_data" "maintenance" {
  input = var.maintenance

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_kubernetes_deployment_scale.down]
    }
  }
}
