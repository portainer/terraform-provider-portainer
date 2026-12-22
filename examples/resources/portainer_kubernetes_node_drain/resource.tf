resource "portainer_kubernetes_node_drain" "maintenance" {
  environment_id = 1
  node_name      = "worker-1"

  ignore_daemon_sets    = true
  delete_empty_dir_data = true
  timeout_seconds       = 300
  grace_period_seconds  = 30
  force                 = false
  disable_eviction      = false
}
