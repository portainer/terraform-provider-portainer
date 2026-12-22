data "portainer_user_activity" "auth" {
  log_type = "auth"
  keyword  = "admin"
  limit    = 20
}

output "auth_logs" {
  value = data.portainer_user_activity.auth.auth_logs
}
