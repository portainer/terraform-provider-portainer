list "portainer_user" "selected" {
  provider         = portainer
  include_resource = true

  config {
    role = 1
  }
}
