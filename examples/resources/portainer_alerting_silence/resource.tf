resource "portainer_alerting_silence" "maintenance" {
  alert_manager_url = "http://alertmanager.monitoring.svc:9093"
  comment           = "Scheduled maintenance window"
  created_by        = "terraform"
  starts_at         = "2026-04-12T00:00:00Z"
  ends_at           = "2026-04-12T06:00:00Z"

  matchers {
    name     = "severity"
    value    = "critical"
    is_regex = false
    is_equal = true
  }
}
