list "portainer_addon" "selected" {
  provider         = portainer
  include_resource = true

  config {
    display_name = "Portal"
  }
}
