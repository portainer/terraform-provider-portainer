resource "portainer_stack" "standalone_repo_ephemeral" {
  name            = "your-standalone-repo"
  deployment_type = "standalone"
  method          = "repository"
  endpoint_id     = 1

  # Ephemeral (write-only) Git credentials
  repository_url_wo      = "https://github.com/example/private-repo"
  repository_username_wo = "gituser"
  repository_password_wo = "super-secret-token"
  repository_wo_version  = 1

  repository_reference_name = "refs/heads/main"
  file_path_in_repository   = "docker-compose.yml"
  tlsskip_verify            = false
  additional_files = [
    "some-other-docker-compose.yml"
  ]

  stack_webhook                 = true
  update_interval               = "10m"
  pull_image                    = true
  force_update                  = true
  git_repository_authentication = true

  env {
    name  = "ENV"
    value = "production"
  }
}
