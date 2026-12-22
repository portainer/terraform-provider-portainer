data "portainer_kubernetes_resource_counts" "prod" {
  endpoint_id = portainer_environment.prod.id
}

output "cluster_size" {
  value = data.portainer_kubernetes_resource_counts.prod
}
