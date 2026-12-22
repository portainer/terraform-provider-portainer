resource "portainer_endpoint_relations" "fleet" {
  relation {
    endpoint_id    = portainer_environment.branch_a.id
    edge_group_ids = [portainer_edge_group.stores.id]
    tag_ids        = [portainer_tag.retail.id]
    group_id       = portainer_endpoint_group.stores.id
  }

  relation {
    endpoint_id    = portainer_environment.branch_b.id
    edge_group_ids = [portainer_edge_group.stores.id]
  }
}
