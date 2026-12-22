action "portainer_deploy" "release" {
  config {
    endpoint_id   = 1
    stack_name    = "shop"
    stack_env_var = "REVISION"
    services_list = "web,api"
    revision      = var.revision
    force_update  = true
  }
}

resource "terraform_data" "revision" {
  input = var.revision

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.portainer_deploy.release]
    }
  }
}
