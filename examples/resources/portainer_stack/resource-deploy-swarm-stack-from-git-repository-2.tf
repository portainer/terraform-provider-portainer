resource "portainer_stack" "swarm_repo_ephemeral" {
  name            = "your-swarm-repo"
  deployment_type = "swarm"
  method          = "repository"
  endpoint_id     = 1

  # Ephemeral (write-only) credentials
  repository_url_wo      = "https://github.com/example/private-repo"
  repository_username_wo = "gituser"
  repository_password_wo = "super-secret-token"
  repository_wo_version  = 1 # bump this value to trigger rotation

  repository_reference_name = "refs/heads/main"
  file_path_in_repository   = "docker-compose.yml"

  env {
    name  = "ENV"
    value = "production"
  }
}
