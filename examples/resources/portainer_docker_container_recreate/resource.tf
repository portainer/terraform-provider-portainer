# Pull the image again and recreate the container whenever the image tag
# the configuration tracks changes.
variable "web_image_tag" {
  type    = string
  default = "1.27"
}

resource "portainer_docker_container_recreate" "web" {
  environment_id = 1
  container      = "web"
  pull_image     = true

  triggers = {
    image_tag = var.web_image_tag
  }
}

output "web_container_id" {
  value = portainer_docker_container_recreate.web.new_container_id
}
