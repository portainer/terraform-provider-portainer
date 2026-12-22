list "portainer_docker_plugin" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    name        = "rclone"
  }
}
