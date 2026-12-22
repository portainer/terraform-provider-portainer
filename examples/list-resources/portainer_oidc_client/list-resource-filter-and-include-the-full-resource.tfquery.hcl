list "portainer_oidc_client" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "Grafana"
  }
}
