list "portainer_d2k_environment" "selected" {
  provider         = portainer
  include_resource = true

  config {
    parent_environment_id = 3
  }
}
