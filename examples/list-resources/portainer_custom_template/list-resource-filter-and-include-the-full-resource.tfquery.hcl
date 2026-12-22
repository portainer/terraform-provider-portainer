list "portainer_custom_template" "selected" {
  provider         = portainer
  include_resource = true

  config {
    title = "web"
  }
}
