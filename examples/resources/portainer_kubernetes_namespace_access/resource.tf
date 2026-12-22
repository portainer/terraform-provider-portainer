resource "portainer_kubernetes_namespace" "example" {
  environment_id = var.environment_id
  name           = var.namespace_name
}

resource "portainer_kubernetes_namespace_access" "example" {
  endpoint_id  = var.environment_id
  namespace_id = var.namespace_name

  users_to_add    = [3, 5]
  users_to_remove = []

  teams_to_add    = [7]
  teams_to_remove = []
}
