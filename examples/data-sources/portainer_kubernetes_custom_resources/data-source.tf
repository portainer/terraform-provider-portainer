data "portainer_kubernetes_custom_resources" "widgets" {
  endpoint_id = portainer_environment.prod.id
  definition  = "widgets.example.com"
}
