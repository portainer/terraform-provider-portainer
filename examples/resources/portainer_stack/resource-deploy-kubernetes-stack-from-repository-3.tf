resource "portainer_stack" "k8s_helm_repo" {
  name                      = "kube-helm-stack"
  deployment_type           = "kubernetes"
  method                    = "repository"
  endpoint_id               = 2
  repository_url            = "https://github.com/example/repo"
  repository_reference_name = "refs/heads/main"
  namespace                 = "default"
  helm_chart_path           = "charts/my-chart"

  # Optional: environment-specific Helm values overrides
  additional_helm_values_files = [
    "values-test.yaml",
    "values-prod.yaml"
  ]

  # Optional, Portainer BE 3.1+: roll back a failed Helm deployment
  atomic = true
}
