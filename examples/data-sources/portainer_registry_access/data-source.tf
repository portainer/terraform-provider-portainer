// Querying a team's access to a registry
data "portainer_registry_access" "team_access" {
  registry_id = 3
  endpoint_id = 1
  team_id     = 2
}

output "team_role" {
  value = data.portainer_registry_access.team_access.role_id
}

// Querying a user's access to a registry
data "portainer_registry_access" "user_access" {
  registry_id = 3
  endpoint_id = 1
  user_id     = 5
}
