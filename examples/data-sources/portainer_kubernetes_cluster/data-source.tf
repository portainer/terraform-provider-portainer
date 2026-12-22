data "portainer_kubernetes_cluster" "prod" {
  environment_id = 1
}

# RBAC-dependent resources are pointless without it.
resource "portainer_kubernetes_namespace_access" "team" {
  count = data.portainer_kubernetes_cluster.prod.rbac_enabled ? 1 : 0
  # ...
}
