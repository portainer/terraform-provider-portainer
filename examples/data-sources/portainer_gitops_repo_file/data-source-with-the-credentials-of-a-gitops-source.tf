data "portainer_gitops_repo_file" "from_source" {
  repository_url = portainer_gitops_source.apps.url
  source_id      = portainer_gitops_source.apps.id
  reference      = "refs/heads/main"
  target_file    = "deploy/values.yaml"
}
