data "portainer_helm_git_dryrun" "from_source" {
  endpoint_id    = 1
  repository_url = portainer_gitops_source.charts.url
  source_id      = portainer_gitops_source.charts.id # Portainer uses the source's URL and credentials
  chart_path     = "charts/my-app"
  release_name   = "my-app"
  namespace      = "default"
}
