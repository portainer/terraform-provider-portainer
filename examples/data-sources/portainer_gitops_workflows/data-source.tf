data "portainer_gitops_workflows" "all" {
  platform     = "kubernetes"
  endpoint_ids = [3, 4]
}

output "failing_workflows" {
  value = [
    for w in data.portainer_gitops_workflows.all.workflows :
    "${w.name}: source=${w.source_status} artifact=${w.artifact_status} target=${w.target_status}"
    if !w.healthy
  ]
}
