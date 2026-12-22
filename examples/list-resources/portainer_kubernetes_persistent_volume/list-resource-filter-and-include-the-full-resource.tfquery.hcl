list "portainer_kubernetes_persistent_volume" "selected" {
  provider         = portainer
  include_resource = true

  config {
    environment_id = 1
  }
}
