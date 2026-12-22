resource "portainer_kubernetes_serviceaccounts" "example" {
  endpoint_id = 4
  namespace   = "default"
  manifest    = file("${path.module}/serviceaccount.yaml")
}
