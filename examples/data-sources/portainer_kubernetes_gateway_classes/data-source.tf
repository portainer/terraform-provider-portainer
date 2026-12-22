data "portainer_kubernetes_gateway_classes" "all" {
  environment_id = 1
}

output "gateway_class_names" {
  value = [for c in data.portainer_kubernetes_gateway_classes.all.gateway_classes : c.name]
}
