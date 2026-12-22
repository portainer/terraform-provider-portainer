list "portainer_kubernetes_clusterrolebinding" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
  }
}
