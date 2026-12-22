resource "portainer_team" "your-team" {
  name = "your-team"
}

resource "portainer_user" "your-user" {
  username = "youruser"
  password = "supersecurepassword"
  role     = 2
  team_id  = portainer_team.your-team.id
}
