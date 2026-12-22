resource "portainer_kubernetes_volume" "example_pv" {
  endpoint_id = 4
  type        = "persistent-volume"
  manifest    = file("${path.module}/pv.yaml")
}
