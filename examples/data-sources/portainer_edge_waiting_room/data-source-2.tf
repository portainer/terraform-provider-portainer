data "portainer_edge_waiting_room" "shops" {
  group_id = portainer_endpoint_group.shops.id
}
