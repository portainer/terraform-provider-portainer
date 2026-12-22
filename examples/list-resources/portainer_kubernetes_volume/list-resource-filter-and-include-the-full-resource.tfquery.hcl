list "portainer_kubernetes_volume" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    namespace   = "default"
    type        = "persistent-volume-claim"
  }
}
