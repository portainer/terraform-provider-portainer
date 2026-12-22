resource "portainer_kubernetes_clusterrolebinding" "example" {
  endpoint_id = 4
  manifest    = file("${path.module}/clusterrolebinding.yaml")
}
