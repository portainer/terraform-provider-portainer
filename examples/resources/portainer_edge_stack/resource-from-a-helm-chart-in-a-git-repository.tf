resource "portainer_edge_stack" "chart_from_git" {
  name                         = "edge-chart-from-git"
  deployment_type              = 1
  edge_groups                  = [portainer_edge_group.example.id]
  repository_url               = "https://github.com/example/charts"
  repository_reference_name    = "refs/heads/main"
  file_path_in_repository      = "charts/app/Chart.yaml"
  helm_chart_path              = "charts/app"
  additional_helm_values_files = ["charts/app/values-edge.yaml"]
  helm_namespace               = "edge-apps"
  helm_atomic                  = true
  helm_timeout                 = "5m0s"
  retry_deploy                 = true
  retry_period                 = 300
}
