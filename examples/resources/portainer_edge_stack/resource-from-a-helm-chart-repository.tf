resource "portainer_edge_stack" "monitoring" {
  name            = "monitoring"
  deployment_type = 1 # Helm charts deploy to Kubernetes
  edge_groups     = [portainer_edge_group.k8s.id]

  helm_config {
    chart_url     = "https://prometheus-community.github.io/helm-charts"
    chart_name    = "kube-prometheus-stack"
    chart_version = "51.2.0"
    namespace     = "monitoring"
    atomic        = true
    timeout       = "5m0s"

    values_inline = yamlencode({
      grafana = {
        enabled = true
      }
    })
  }
}
