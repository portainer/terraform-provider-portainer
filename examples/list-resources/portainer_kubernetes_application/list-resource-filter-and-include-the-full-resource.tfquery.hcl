list "portainer_kubernetes_application" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    namespace   = "default"
  }
}
