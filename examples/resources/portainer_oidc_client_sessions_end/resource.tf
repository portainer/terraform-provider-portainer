resource "portainer_oidc_client_sessions_end" "this" {
  client_id = tonumber(portainer_oidc_client.grafana.id)
  user_id   = var.user_id

  triggers = {
    reason = var.reason
  }
}
