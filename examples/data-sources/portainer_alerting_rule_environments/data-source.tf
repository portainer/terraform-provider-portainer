data "portainer_alerting_rule_environments" "cpu_saturation" {
  rule_id = portainer_alerting_rule_groups.cpu_saturation.rule_id
}

output "alert_rule_undelivered" {
  value = data.portainer_alerting_rule_environments.cpu_saturation.error
}
