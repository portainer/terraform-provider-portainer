action "portainer_webhook_execute" "redeploy" {
  config {
    stack_id = var.stack_webhook_id
  }
}

resource "terraform_data" "image" {
  input = var.image_tag

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_webhook_execute.redeploy]
    }
  }
}
