data "portainer_edge_update_schedules_active" "shops" {
  environment_ids = [12, 13]
}

output "updates_in_flight" {
  value = length(data.portainer_edge_update_schedules_active.shops.schedules) > 0
}
