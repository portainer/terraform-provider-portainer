action "portainer_stack_migrate" "to_prod" {
  config {
    stack_id           = 7
    target_endpoint_id = 2
  }
}

resource "terraform_data" "promotion" {
  input = var.promote

  lifecycle {
    action_trigger {
      events    = [after_update]
      condition = var.promote
      actions   = [action.portainer_stack_migrate.to_prod]
    }
  }
}
