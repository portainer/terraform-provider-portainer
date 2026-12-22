data "portainer_edge_waiting_room" "pending" {}

resource "portainer_endpoint_trust" "fleet" {
  for_each = toset([for e in data.portainer_edge_waiting_room.pending.environments : tostring(e.id)])

  endpoint_id    = tonumber(each.value)
  group_id       = portainer_endpoint_group.shops.id
  edge_group_ids = [portainer_edge_group.shops.id]
  tag_ids        = [portainer_tag.pos.id]
}
