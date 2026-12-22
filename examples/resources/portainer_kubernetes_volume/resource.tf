resource "portainer_kubernetes_volume" "example_pvc" {
  endpoint_id = 4
  namespace   = "default"
  type        = "persistent-volume-claim"
  manifest    = file("${path.module}/pvc.yaml")
}
