list "portainer_docker_config" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    name        = "app-config"
  }
}
