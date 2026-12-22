resource "portainer_kubernetes_role" "example" {
  endpoint_id = 4
  namespace   = "default"
  manifest    = file("${path.module}/role.yaml")
}
