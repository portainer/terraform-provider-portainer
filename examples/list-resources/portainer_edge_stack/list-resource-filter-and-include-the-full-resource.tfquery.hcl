list "portainer_edge_stack" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "web"
  }
}
