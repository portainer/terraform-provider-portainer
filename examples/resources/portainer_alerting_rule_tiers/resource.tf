resource "portainer_alerting_rule_tiers" "cpu_saturation" {
  rule_id            = 7
  enabled            = true
  condition_operator = ">"
  duration           = 5

  tier {
    severity  = "critical"
    threshold = 90
  }

  tier {
    severity  = "warning"
    threshold = 75
  }
}
