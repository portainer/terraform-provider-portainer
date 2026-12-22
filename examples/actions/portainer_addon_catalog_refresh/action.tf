action "portainer_addon_catalog_refresh" "now" {}

resource "portainer_settings" "this" {
  # ... (addon catalog URL)

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_addon_catalog_refresh.now]
    }
  }
}
