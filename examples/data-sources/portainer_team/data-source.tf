data "portainer_team" "developers" {
  name = "Developers"
}

output "team_id" {
  value = data.portainer_team.developers.id
}
