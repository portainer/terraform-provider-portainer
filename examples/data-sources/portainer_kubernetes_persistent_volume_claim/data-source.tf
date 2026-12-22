data "portainer_kubernetes_persistent_volume_claim" "data" {
  endpoint_id = portainer_environment.prod.id
  namespace   = "apps"
  name        = "data"
}
