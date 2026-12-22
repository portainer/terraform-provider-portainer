list "portainer_tag" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "production"
  }
}
