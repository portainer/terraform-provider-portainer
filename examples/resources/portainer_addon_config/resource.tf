resource "portainer_addon_config" "portal" {
  addon_id = portainer_addon.portal.addon_id

  entry {
    key   = "BASE_DOMAIN"
    value = "apps.example.com"
  }

  entry {
    key       = "API_TOKEN"
    value     = var.portal_api_token
    sensitive = true
  }
}
