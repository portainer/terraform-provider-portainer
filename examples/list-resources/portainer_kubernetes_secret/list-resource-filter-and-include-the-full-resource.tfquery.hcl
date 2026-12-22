list "portainer_kubernetes_secret" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    namespace   = "default"
  }
}
