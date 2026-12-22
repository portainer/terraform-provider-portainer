resource "portainer_user" "example_user" {
  username  = "exampleuser"
  password  = "SuperStrongPassword123!"
  role      = 2
  ldap_user = false
}

resource "portainer_team" "example_team" {
  name = "dev-team"
}

resource "portainer_team_membership" "membership" {
  role    = 2
  team_id = portainer_team.example_team.id
  user_id = portainer_user.example_user.id
}
