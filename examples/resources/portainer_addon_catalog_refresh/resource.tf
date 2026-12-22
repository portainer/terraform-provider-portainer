resource "portainer_addon_catalog_refresh" "now" {
  triggers = {
    # Refresh again whenever the catalog is expected to have changed.
    catalog_release = "2026-11"
  }
}

data "portainer_addon_catalog" "catalog" {
  depends_on = [portainer_addon_catalog_refresh.now]
}
