list "portainer_team" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "devops"
  }
}
