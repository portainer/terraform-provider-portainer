data "portainer_team_membership" "my_membership" {
  team_id = 1
  user_id = 5
}

output "user_role_in_team" {
  value = data.portainer_team_membership.my_membership.role
}
