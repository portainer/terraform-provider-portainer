list "portainer_team_membership" "selected" {
  provider         = portainer
  include_resource = true

  config {
    team_id = 2
  }
}
