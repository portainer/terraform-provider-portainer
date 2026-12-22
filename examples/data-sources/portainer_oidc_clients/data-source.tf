data "portainer_oidc_clients" "grafana" {
  name = "Grafana"
}

output "grafana_oauth_client_id" {
  value = data.portainer_oidc_clients.grafana.clients[0].client_id
}

output "grafana_secret_ids" {
  value = data.portainer_oidc_clients.grafana.clients[0].secrets[*].id
}
