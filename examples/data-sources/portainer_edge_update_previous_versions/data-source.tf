data "portainer_edge_update_previous_versions" "shops" {
  edge_group_ids = [portainer_edge_group.shops.id]
}
