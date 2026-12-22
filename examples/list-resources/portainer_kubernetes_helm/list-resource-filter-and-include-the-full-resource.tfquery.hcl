list "portainer_kubernetes_helm" "selected" {
  provider         = portainer
  include_resource = true

  config {
    environment_id = 1
    namespace      = "default"
  }
}
