list "portainer_environment" "selected" {
  provider         = portainer
  include_resource = true

  config {
    group_id = 1
  }
}
