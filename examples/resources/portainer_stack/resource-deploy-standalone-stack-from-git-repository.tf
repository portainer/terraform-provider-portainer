resource "portainer_stack" "standalone_repo" {
  name                      = "your-standalone-repo"
  deployment_type           = "standalone"
  method                    = "repository"
  endpoint_id               = 1
  repository_url            = "https://github.com/example/repo"
  repository_reference_name = "refs/heads/main"
  file_path_in_repository   = "docker-compose.yml"
  tlsskip_verify            = false
  additional_files = [
    "some-other-docker-compose.yml"
  ]

  # Optional GitOps enhancements:
  stack_webhook                 = true # Enables GitOps webhook
  update_interval               = "5m" # Auto-update interval
  pull_image                    = true # Pull latest image on update
  force_update                  = true # Prune services not in compose file
  git_repository_authentication = true # If authentication is required
  repository_username           = "gituser"
  repository_password           = "secure"
}

output "webhook_url" {
  description = "GitOps webhook trigger URL"
  value       = portainer_stack.standalone_repo.webhook_url
  sensitive   = true
}
