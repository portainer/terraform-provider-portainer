list "portainer_endpoint_group_access" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_group_id = 2
  }
}
