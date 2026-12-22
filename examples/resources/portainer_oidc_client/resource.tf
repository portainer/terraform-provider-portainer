resource "portainer_settings" "this" {
  oidc_provider {
    public_url = "https://portainer.example.com"
  }
}

resource "portainer_oidc_client" "grafana" {
  name             = "Grafana"
  description      = "Dashboards"
  redirect_uris    = ["https://grafana.example.com/login/generic_oauth"]
  homepage_url     = "https://grafana.example.com"
  show_in_launcher = true
  groups_claim     = true

  team_access_policies = {
    (portainer_team.ops.id) = 1
  }
}

output "grafana_oauth_client_id" {
  value = portainer_oidc_client.grafana.client_id
}

output "grafana_oauth_client_secret" {
  value     = portainer_oidc_client.grafana.client_secret
  sensitive = true
}
