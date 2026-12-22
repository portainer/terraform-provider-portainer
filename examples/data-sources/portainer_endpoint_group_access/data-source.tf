// Querying a team's access to an endpoint group
data "portainer_endpoint_group_access" "team_access" {
  endpoint_group_id = 1
  team_id           = 2
}

output "team_role" {
  value = data.portainer_endpoint_group_access.team_access.role_id
}

// Querying a user's access to an endpoint group
data "portainer_endpoint_group_access" "user_access" {
  endpoint_group_id = 1
  user_id           = 5
}
