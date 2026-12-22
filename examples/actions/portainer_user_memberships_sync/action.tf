action "portainer_user_memberships_sync" "alice" {
  config {
    user_id = portainer_user.alice.id
  }
}

resource "portainer_ldap_settings" "this" {
  # ...

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.portainer_user_memberships_sync.alice]
    }
  }
}
