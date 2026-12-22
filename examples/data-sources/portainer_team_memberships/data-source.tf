data "portainer_team_memberships" "platform" {
  team_id = portainer_team.platform.id
}

output "platform_leaders" {
  value = data.portainer_team_memberships.platform.leader_user_ids
}
