action "portainer_endpoint_snapshot" "all" {}

# Refresh Portainer's view of every environment after a stack is deployed.
resource "portainer_stack" "app" {
  # ...

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.portainer_endpoint_snapshot.all]
    }
  }
}
