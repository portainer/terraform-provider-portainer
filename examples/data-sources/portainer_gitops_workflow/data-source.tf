data "portainer_gitops_workflow" "web" {
  workflow_id = 5
}

# Block a downstream change until the workflow has converged.
resource "portainer_kubernetes_deployment_scale" "web" {
  count = data.portainer_gitops_workflow.web.healthy ? 1 : 0

  environment_id  = 1
  namespace       = "prod"
  deployment_name = "web"
  replicas        = 3
}
