action "portainer_omni_node_reboot" "worker1" {
  config {
    credential_id = 4
    cluster       = "talos-prod"
    node          = "worker-1"
  }
}

resource "terraform_data" "kernel_args" {
  input = var.kernel_args

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_omni_node_reboot.worker1]
    }
  }
}
