list "portainer_endpoint_group" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "production"
  }
}
