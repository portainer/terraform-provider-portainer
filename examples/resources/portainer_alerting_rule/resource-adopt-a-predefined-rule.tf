data "portainer_alerting_rules" "node_not_ready" {
  name = "Node NotReady"
}

resource "portainer_alerting_rule" "node_not_ready" {
  rule_id  = data.portainer_alerting_rules.node_not_ready.rules[0].rule_id
  enabled  = true
  severity = "critical"
  duration = 5
}
