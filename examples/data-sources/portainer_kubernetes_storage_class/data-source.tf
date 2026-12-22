data "portainer_kubernetes_storage_class" "fast" {
  endpoint_id = portainer_environment.prod.id
  name        = "fast-ssd"
}
