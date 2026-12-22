data "portainer_gitops_repo_refs" "private" {
  repository_url = "https://github.com/my-org/private-repo.git"
  username       = "my-user"
  password       = var.git_password
}
