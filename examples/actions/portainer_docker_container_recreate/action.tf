variable "web_image_tag" {
  type    = string
  default = "1.27"
}

action "portainer_docker_container_recreate" "web" {
  config {
    environment_id = 1
    container      = "web"
    pull_image     = true
  }
}

resource "terraform_data" "web_image" {
  input = var.web_image_tag

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_docker_container_recreate.web]
    }
  }
}
