list "portainer_kubernetes_scoped_kubeconfig" "selected" {
  provider         = portainer
  include_resource = true

  config {
    environment_id = 1
  }
}
