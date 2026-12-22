resource "portainer_addon_access" "portal" {
  addon_id = portainer_addon.portal.addon_id
  enabled  = true

  user_access {
    user_id = portainer_user.alice.id
    role_id = 2
  }

  team_access {
    team_id = portainer_team.platform.id
    role_id = 1
  }
}
