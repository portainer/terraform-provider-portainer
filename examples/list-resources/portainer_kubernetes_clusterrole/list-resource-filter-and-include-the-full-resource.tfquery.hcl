list "portainer_kubernetes_clusterrole" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
  }
}
