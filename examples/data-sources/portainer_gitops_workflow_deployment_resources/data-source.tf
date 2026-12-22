data "portainer_gitops_workflow_deployment_resources" "web" {
  workflow_id   = portainer_gitops_workflow.apps.workflow_id
  deployment_id = portainer_gitops_workflow.apps.artifact[0].artifact_id
}

output "web_deployments" {
  value = [
    for r in data.portainer_gitops_workflow_deployment_resources.web.resources :
    "${r.namespace}/${r.name}" if r.kind == "Deployment"
  ]
}
