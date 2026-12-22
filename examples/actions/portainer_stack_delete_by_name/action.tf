action "portainer_stack_delete_by_name" "legacy" {
  config {
    endpoint_id = 1
    name        = "legacy"
    namespace   = "shop"
    external    = true
  }
}

resource "portainer_kubernetes_namespace" "shop" {
  # ...

  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.portainer_stack_delete_by_name.legacy]
    }
  }
}
