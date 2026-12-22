resource "portainer_stack" "repo_with_creds" {
  name                      = "repo-with-existing-creds"
  deployment_type           = "standalone"
  method                    = "repository"
  endpoint_id               = 1
  repository_url            = "https://github.com/example/private-repo"
  repository_reference_name = "refs/heads/main"
  file_path_in_repository   = "docker-compose.yml"

  # Reference existing Git credentials by ID instead of providing username/password
  # Portainer < 2.43: shared Git credential ID
  repository_git_credential_id = 5

  # Portainer 2.43 STS+: the credentials model was replaced by "Sources".
  # Reference an existing Source instead; on 2.43+ repository_git_credential_id is ignored.
  # source_id = 3
}
