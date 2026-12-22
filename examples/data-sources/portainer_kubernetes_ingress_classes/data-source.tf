data "portainer_kubernetes_ingress_classes" "all" {
  environment_id = 1
}

output "ingress_class_names" {
  value = [for c in data.portainer_kubernetes_ingress_classes.all.ingress_classes : c.name]
}

# Fall back to the cluster default when nothing else is configured.
locals {
  ingress_class = coalesce(
    var.ingress_class,
    data.portainer_kubernetes_ingress_classes.all.default_ingress_class,
  )
}
