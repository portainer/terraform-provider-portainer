data "portainer_user_activity" "recent" {
  log_type = "activity"
  limit    = 50
}

output "activity_logs" {
  value = data.portainer_user_activity.recent.activity_logs
}
