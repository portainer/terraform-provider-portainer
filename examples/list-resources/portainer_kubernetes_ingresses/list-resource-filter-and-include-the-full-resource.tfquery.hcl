list "portainer_kubernetes_ingresses" "selected" {
  provider         = portainer
  include_resource = true

  config {
    environment_id = 1
    namespace      = "default"
  }
}
