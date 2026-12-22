resource "portainer_alerting_silence" "regex_silence" {
  alert_manager_url = "http://alertmanager.monitoring.svc:9093"
  comment           = "Suppress disk alerts on test nodes"
  created_by        = "terraform"
  starts_at         = "2026-04-12T00:00:00Z"
  ends_at           = "2026-04-13T00:00:00Z"

  matchers {
    name     = "alertname"
    value    = "DiskSpace.*"
    is_regex = true
    is_equal = true
  }

  matchers {
    name     = "environment"
    value    = "test"
    is_regex = false
    is_equal = true
  }
}
