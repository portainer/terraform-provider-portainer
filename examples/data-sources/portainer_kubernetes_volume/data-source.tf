data "portainer_kubernetes_volume" "data" {
  endpoint_id = portainer_environment.prod.id
  namespace   = "apps"
  volume      = "data"
}

output "volume_reclaim_policy" {
  value = data.portainer_kubernetes_volume.data.persistent_volume_reclaim_policy
}
