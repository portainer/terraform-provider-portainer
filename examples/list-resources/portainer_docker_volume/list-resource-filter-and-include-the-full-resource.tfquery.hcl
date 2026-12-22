list "portainer_docker_volume" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    name        = "data"
  }
}
