action "portainer_endpoint_service_update" "web" {
  config {
    endpoint_id  = 1
    service_name = "shop_web"
    pull_image   = true
  }
}

resource "terraform_data" "image" {
  input = var.image_tag

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_endpoint_service_update.web]
    }
  }
}
