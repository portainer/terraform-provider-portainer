resource "portainer_kubernetes_clusterrole" "example" {
  endpoint_id = 4
  manifest    = file("${path.module}/clusterrole.yaml")
}
