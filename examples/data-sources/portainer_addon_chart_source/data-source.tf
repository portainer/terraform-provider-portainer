data "portainer_addon_chart_source" "portal" {
  addon_id    = "portal-template"
  registry_id = portainer_registry.internal.id
  chart       = "portainer/charts/portal"
}

resource "portainer_addon" "portal" {
  addon_id    = data.portainer_addon_chart_source.portal.addon_id
  registry_id = portainer_registry.internal.id
  chart       = "portainer/charts/portal"
  version     = data.portainer_addon_chart_source.portal.versions[0]
}
