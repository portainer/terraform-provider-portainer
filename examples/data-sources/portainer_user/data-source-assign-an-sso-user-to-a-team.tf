data "portainer_user" "azure_user" {
  username = "employee@mycompany.onmicrosoft.com"
}

data "portainer_team" "developers" {
  name = "Developers"
}

resource "portainer_team_membership" "assign_dev" {
  team_id = data.portainer_team.developers.id
  user_id = data.portainer_user.azure_user.id
  role    = 2 # member
}
