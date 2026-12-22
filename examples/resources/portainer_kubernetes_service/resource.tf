resource "portainer_kubernetes_service" "example" {
  endpoint_id = 4
  namespace   = "default"
  manifest    = file("${path.module}/service.yaml")
}
