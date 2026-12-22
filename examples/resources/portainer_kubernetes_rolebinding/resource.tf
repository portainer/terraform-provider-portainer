resource "portainer_kubernetes_rolebinding" "example" {
  endpoint_id = 4
  namespace   = "default"
  manifest    = file("${path.module}/rolebinding.yaml")
}
