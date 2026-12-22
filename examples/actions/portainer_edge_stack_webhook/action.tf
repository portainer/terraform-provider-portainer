action "portainer_edge_stack_webhook" "redeploy" {
  config {
    webhook_id = "4c1b2a3e-0000-4000-8000-000000000000"
  }
}

resource "terraform_data" "release" {
  input = var.release

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_edge_stack_webhook.redeploy]
    }
  }
}
