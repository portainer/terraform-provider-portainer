list "portainer_docker_node" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    name        = "worker-1"
  }
}
