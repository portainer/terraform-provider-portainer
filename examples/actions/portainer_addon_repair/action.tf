action "portainer_addon_repair" "portal" {
  config {
    addon_id = "portal-template"
  }
}

resource "terraform_data" "portal_credential" {
  input = var.portal_credential_rotation

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_addon_repair.portal]
    }
  }
}
