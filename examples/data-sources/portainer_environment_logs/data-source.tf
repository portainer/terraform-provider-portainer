data "portainer_environment_logs" "errors" {
  endpoint_id = portainer_environment.prod.id
  from        = "2026-01-01T00:00:00Z"
  to          = "2026-01-02T00:00:00Z"
  namespace   = "apps"
  severity    = "error"
  limit       = 100
}
