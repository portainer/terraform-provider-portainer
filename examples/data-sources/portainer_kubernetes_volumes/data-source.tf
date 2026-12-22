data "portainer_kubernetes_volumes" "all" {
  endpoint_id       = portainer_environment.prod.id
  with_applications = true
}

output "volume_names" {
  value = [for v in jsondecode(data.portainer_kubernetes_volumes.all.volumes) : v.persistentVolumeClaim.name]
}
