resource "portainer_kubernetes_configmaps" "example" {
  endpoint_id = 4
  namespace   = "default"
  manifest    = file("${path.module}/configmaps.yaml")
}
