list "portainer_registry_access" "selected" {
  provider         = portainer
  include_resource = true

  config {
    registry_id = 3
    endpoint_id = 1
  }
}
