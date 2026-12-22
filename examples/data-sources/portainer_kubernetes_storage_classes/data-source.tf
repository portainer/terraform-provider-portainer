data "portainer_kubernetes_storage_classes" "all" {
  endpoint_id = portainer_environment.prod.id
}

output "default_storage_class" {
  value = one([for c in data.portainer_kubernetes_storage_classes.all.storage_classes : c.name if c.is_default])
}
