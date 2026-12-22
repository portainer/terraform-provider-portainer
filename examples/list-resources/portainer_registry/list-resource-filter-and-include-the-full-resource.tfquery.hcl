list "portainer_registry" "selected" {
  provider         = portainer
  include_resource = true

  config {
    type = 3
  }
}
