data "portainer_kubernetes_crd" "all" {
  environment_id = 1
}

output "crd_names" {
  value = [for crd in data.portainer_kubernetes_crd.all.crds : crd.name]
}
