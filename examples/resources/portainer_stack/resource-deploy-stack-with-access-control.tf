resource "portainer_stack" "restricted_stack" {
  name            = "restricted-stack"
  deployment_type = "standalone"
  method          = "string"
  endpoint_id     = 1

  stack_file_content = <<-EOT
    version: "3"
    services:
      web:
        image: nginx
  EOT

  # Access Control
  ownership        = "restricted"
  authorized_teams = [1, 2] # IDs of authorized teams
  authorized_users = [5]    # IDs of authorized users
}
