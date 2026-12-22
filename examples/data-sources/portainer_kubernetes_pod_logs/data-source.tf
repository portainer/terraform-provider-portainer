data "portainer_kubernetes_pod_logs" "web" {
  environment_id = 1
  namespace      = "default"
  pod_name       = "web-6b8f7d9c4d-abcde"
  container      = "web"
  tail_lines     = 200
  timestamps     = true
}

output "web_log_tail" {
  value = data.portainer_kubernetes_pod_logs.web.logs
}
