data "portainer_edge_waiting_room" "pending" {}

output "awaiting_trust" {
  value = data.portainer_edge_waiting_room.pending.endpoint_ids
}
