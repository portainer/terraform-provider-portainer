data "portainer_edge_update_schedule_info" "fleet" {}

output "agents_behind" {
  value = data.portainer_edge_update_schedule_info.fleet.outdated_count
}
