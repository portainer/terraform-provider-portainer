action "portainer_gitops_workflow_reconcile" "now" {
  config {
    workflow_id = portainer_gitops_workflow.apps.id
  }
}

resource "terraform_data" "release" {
  input = var.release

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_gitops_workflow_reconcile.now]
    }
  }
}
