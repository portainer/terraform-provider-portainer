data "portainer_kubernetes_custom_resource" "prod_widget" {
  endpoint_id = portainer_environment.prod.id
  definition  = "widgets.example.com"
  namespace   = "apps"
  name        = "prod"
}

output "widget_spec" {
  value = jsondecode(data.portainer_kubernetes_custom_resource.prod_widget.manifest).spec
}
