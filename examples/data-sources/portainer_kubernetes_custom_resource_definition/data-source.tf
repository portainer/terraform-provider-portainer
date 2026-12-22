data "portainer_kubernetes_custom_resource_definition" "widgets" {
  endpoint_id = portainer_environment.prod.id
  name        = "widgets.example.com"
}
