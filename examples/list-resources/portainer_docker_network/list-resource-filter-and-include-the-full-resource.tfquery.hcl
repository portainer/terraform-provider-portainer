list "portainer_docker_network" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    name        = "backend"
  }
}
