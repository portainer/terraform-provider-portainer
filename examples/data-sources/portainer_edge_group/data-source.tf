data "portainer_edge_group" "retail_stores" {
  name = "Retail-Stores"
}

output "edge_group_id" {
  value = data.portainer_edge_group.retail_stores.id
}
