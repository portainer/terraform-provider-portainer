data "portainer_oidc_client_sessions" "grafana" {
  client_id = tonumber(portainer_oidc_client.grafana.id)
}

output "grafana_signed_in_users" {
  value = distinct(data.portainer_oidc_client_sessions.grafana.sessions[*].username)
}
