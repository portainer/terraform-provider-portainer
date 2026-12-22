list "portainer_edge_configurations" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "device-config"
  }
}
