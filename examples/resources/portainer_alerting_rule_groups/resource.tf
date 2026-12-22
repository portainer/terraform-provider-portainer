resource "portainer_alerting_rule_groups" "cpu_saturation" {
  rule_id            = 7
  endpoint_group_ids = [portainer_endpoint_group.shops.id, portainer_endpoint_group.warehouses.id]
}
