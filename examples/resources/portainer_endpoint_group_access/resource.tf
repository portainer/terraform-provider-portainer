# Create a team
resource "portainer_team" "dev_team" {
  name = "Development"
}

# Create an endpoint group
resource "portainer_endpoint_group" "example" {
  name        = "example-group"
  description = "A group for development endpoints"
}

# Assign access to the team for the endpoint group
resource "portainer_endpoint_group_access" "dev_team_access" {
  endpoint_group_id = portainer_endpoint_group.example.id
  team_id           = portainer_team.dev_team.id
  role_id           = 0 # 0 = Standard User (usually implies read-only or standard access depending on global settings)
}

# Assign access to a specific user for the endpoint group
# resource "portainer_endpoint_group_access" "user_access" {
#   endpoint_group_id = portainer_endpoint_group.example.id
#   user_id           = 25
#   role_id           = 0
# }
