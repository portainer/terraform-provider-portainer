data "portainer_kubernetes_scoped_kubeconfigs" "all" {}

data "portainer_kubernetes_scoped_kubeconfigs" "prod" {
  environment_id = 4
}

output "active_scoped_kubeconfigs" {
  value = [for k in data.portainer_kubernetes_scoped_kubeconfigs.all.scoped_kubeconfigs : "${k.username}: ${k.description}" if k.active]
}
