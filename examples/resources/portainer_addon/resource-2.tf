resource "portainer_addon" "portal" {
  addon_id          = "portal-template"
  registry_id       = portainer_registry.internal.id
  chart             = "portainer/charts/portal"
  image_registry_id = portainer_registry.internal.id
}
