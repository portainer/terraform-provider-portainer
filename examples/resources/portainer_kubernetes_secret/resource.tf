resource "portainer_kubernetes_secret" "example" {
  endpoint_id = 4
  namespace   = "default"
  manifest    = file("${path.module}/secret.yaml")
}
