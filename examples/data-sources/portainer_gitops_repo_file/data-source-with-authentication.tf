data "portainer_gitops_repo_file" "private_file" {
  repository_url = "https://github.com/my-org/private-repo.git"
  reference      = "refs/heads/main"
  target_file    = "deploy/values.yaml"
  username       = "my-user"
  password       = var.git_password
}
