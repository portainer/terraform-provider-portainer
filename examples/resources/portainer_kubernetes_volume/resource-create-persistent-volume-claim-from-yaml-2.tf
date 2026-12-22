resource "portainer_kubernetes_volume" "example_va" {
  endpoint_id = 4
  type        = "volume-attachment"
  manifest    = file("${path.module}/volume-attachment.yaml")
}
