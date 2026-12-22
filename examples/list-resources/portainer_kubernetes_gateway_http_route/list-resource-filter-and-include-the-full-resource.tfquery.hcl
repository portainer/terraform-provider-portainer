list "portainer_kubernetes_gateway_http_route" "selected" {
  provider         = portainer
  include_resource = true

  config {
    environment_id = 1
    namespace      = "default"
  }
}
