data "portainer_kubernetes_custom_resource_definitions" "all" {
  endpoint_id = portainer_environment.prod.id
}

output "crd_names" {
  value = [for c in data.portainer_kubernetes_custom_resource_definitions.all.definitions : c.name]
}
