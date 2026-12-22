resource "portainer_edge_stack" "example_git" {
  name                      = "nginx-edge-git"
  deployment_type           = 0
  edge_groups               = [1]
  repository_url            = "https://github.com/example/repo"
  repository_username       = "gituser"
  repository_password       = "supersecret"
  repository_reference_name = "refs/heads/main"
  file_path_in_repository   = "docker-compose.yml"
  environment = {
    FOO  = "BAR"
    FOO2 = "test"
  }
}
