resource "portainer_kubernetes_application" "example" {
  endpoint_id = 4
  namespace   = "default"
  manifest    = file("${path.module}/application.yaml")

  timeouts {
    create = "15m"
    update = "15m"
    delete = "10m"
  }
}
