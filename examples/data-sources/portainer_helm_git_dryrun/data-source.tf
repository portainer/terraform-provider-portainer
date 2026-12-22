data "portainer_helm_git_dryrun" "test" {
  endpoint_id    = 1
  repository_url = "https://github.com/my-org/helm-charts.git"
  reference_name = "refs/heads/main"
  chart_path     = "charts/my-app"
  release_name   = "my-app"
  namespace      = "default"
  values_files   = ["values.yaml", "values-prod.yaml"]
}

output "rendered_manifest" {
  value = data.portainer_helm_git_dryrun.test.manifest
}
