resource "portainer_oidc_client_secret" "grafana" {
  client_id   = tonumber(portainer_oidc_client.grafana.id)
  description = "production"
  expires_at  = 1924992000 # 2031-01-01

  # Increase to issue a new value; the old one keeps working for a day.
  regenerate_version      = 1
  old_secret_grace_period = "24h"
}

output "grafana_oauth_client_secret" {
  value     = portainer_oidc_client_secret.grafana.value
  sensitive = true
}
