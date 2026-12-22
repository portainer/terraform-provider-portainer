resource "portainer_gitops_workflow_reconcile" "now" {
  workflow_id = portainer_gitops_workflow.apps.workflow_id

  triggers = {
    revision = var.source_revision
  }
}
