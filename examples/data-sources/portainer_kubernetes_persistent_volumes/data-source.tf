data "portainer_kubernetes_persistent_volumes" "prod" {
  environment_id = 1
}

# Storage whose claim is gone but which Retain kept from being reclaimed.
output "orphaned_storage" {
  value = [
    for v in data.portainer_kubernetes_persistent_volumes.prod.persistent_volumes : v.name
    if v.phase == "Released"
  ]
}
