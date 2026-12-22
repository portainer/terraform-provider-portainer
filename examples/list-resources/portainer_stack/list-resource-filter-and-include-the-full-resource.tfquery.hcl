list "portainer_stack" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id     = 1
    deployment_type = "swarm"
  }
}
