list "portainer_kubernetes_storage" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
  }
}
