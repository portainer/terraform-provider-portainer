resource "portainer_edge_update_schedules" "example" {
  name           = "scheduled-edge-update"
  agent_image    = "portainer/agent:2.19.0"
  updater_image  = "portainer/portainer-updater:2.19.0"
  registry_id    = 1
  scheduled_time = "2025-05-10T10:00:00Z"
  group_ids      = [1]
  type           = 0 # 0 = update, 1 = rollback
}
