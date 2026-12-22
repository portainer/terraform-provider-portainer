list "portainer_edge_group" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "branch-offices"
  }
}
