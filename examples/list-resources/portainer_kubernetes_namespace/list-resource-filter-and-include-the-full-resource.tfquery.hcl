list "portainer_kubernetes_namespace" "selected" {
  provider         = portainer
  include_resource = true

  config {
    environment_id = 1
    include_system = true
  }
}
