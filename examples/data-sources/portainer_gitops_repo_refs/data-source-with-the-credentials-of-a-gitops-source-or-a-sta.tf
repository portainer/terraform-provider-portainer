data "portainer_gitops_repo_refs" "from_source" {
  repository_url = portainer_gitops_source.apps.url
  source_id      = portainer_gitops_source.apps.id # Portainer uses the source's URL and credentials
}

data "portainer_gitops_repo_refs" "from_stack" {
  repository_url = "https://github.com/my-org/private-repo.git"
  stack_id       = portainer_stack.app.id # reuse the stack's stored Git credentials
}
