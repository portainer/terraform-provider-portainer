list "portainer_edge_update_schedules" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "fleet-update"
  }
}
