action "portainer_backup_local_run" "now" {}

resource "terraform_data" "release" {
  input = var.release

  lifecycle {
    action_trigger {
      events  = [before_update]
      actions = [action.portainer_backup_local_run.now]
    }
  }
}
