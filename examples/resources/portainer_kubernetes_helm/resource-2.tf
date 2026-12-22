resource "portainer_kubernetes_helm" "example" {
  environment_id = 4
  chart          = "nginx"
  name           = "my-nginx"
  namespace      = "default"
  repo           = "https://charts.bitnami.com/bitnami"
  values         = ""

  timeouts {
    create = "20m"
    delete = "15m"
  }
}
