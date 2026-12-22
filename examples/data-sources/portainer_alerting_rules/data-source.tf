data "portainer_alerting_rules" "node_not_ready" {
  name = "Node NotReady"
}

resource "portainer_alerting_rule" "node_not_ready" {
  rule_id = data.portainer_alerting_rules.node_not_ready.rules[0].rule_id
  enabled = true
}

data "portainer_alerting_rules" "security" {
  category = "security"
}

output "security_rule_names" {
  value = data.portainer_alerting_rules.security.rules[*].name
}
