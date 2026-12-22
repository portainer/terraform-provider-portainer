resource "portainer_addon_repair" "portal" {
  addon_id = portainer_addon.portal.addon_id

  triggers = {
    health = portainer_addon.portal.health_status
  }
}
