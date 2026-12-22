resource "portainer_alerting_rule_groups" "custom" {
  rule_id            = portainer_alerting_rule.disk_pressure.rule_id
  endpoint_group_ids = [portainer_endpoint_group.shops.id]
}
