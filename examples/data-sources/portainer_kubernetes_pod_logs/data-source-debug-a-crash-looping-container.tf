data "portainer_kubernetes_pod_logs" "crashed" {
  environment_id = 1
  namespace      = "default"
  pod_name       = "web-6b8f7d9c4d-abcde"
  container      = "web"
  previous       = true
}
