list "portainer_edge_job" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "cleanup"
  }
}
