action "portainer_stack_associate" "adopt" {
  config {
    stack_id    = 7
    endpoint_id = 2
    swarm_id    = "jpofkc0i9uo9wtx1zesuk649w"
  }
}

resource "portainer_environment" "swarm" {
  # ...

  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.portainer_stack_associate.adopt]
    }
  }
}
