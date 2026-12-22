resource "portainer_kubernetes_storage" "example" {
  endpoint_id = 4
  manifest    = file("${path.module}/storage.yaml")
}
