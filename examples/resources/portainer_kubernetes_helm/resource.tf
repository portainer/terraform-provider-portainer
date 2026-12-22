resource "portainer_kubernetes_helm" "example" {
  environment_id = 4
  chart          = "nginx"
  name           = "my-nginx"
  namespace      = "default"
  repo           = "https://charts.bitnami.com/bitnami"
  values         = ""
  version        = "18.2.0"
  atomic         = true
}
