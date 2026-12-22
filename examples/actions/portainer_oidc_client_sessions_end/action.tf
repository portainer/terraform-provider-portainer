action "portainer_oidc_client_sessions_end" "now" {
  config {
    client_id = tonumber(portainer_oidc_client.grafana.id)
    user_id   = var.user_id
  }
}
