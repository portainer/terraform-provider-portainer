action "portainer_kubernetes_delete_object" "legacy" {
  config {
    environment_id = 1
    resource_type  = "services"
    namespace      = "shop"
    names          = ["legacy-web", "legacy-api"]
  }
}

resource "portainer_kubernetes_application" "web" {
  # ...

  lifecycle {
    action_trigger {
      events  = [before_create]
      actions = [action.portainer_kubernetes_delete_object.legacy]
    }
  }
}
