action "portainer_check" "rollout" {
  config {
    endpoint_id   = 1
    stack_name    = "shop"
    services_list = "web,api"
    revision      = var.revision
  }
}

resource "terraform_data" "revision" {
  input = var.revision

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.portainer_deploy.release, action.portainer_check.rollout]
    }
  }
}
