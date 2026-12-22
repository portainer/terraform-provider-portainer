resource "portainer_kubernetes_namespace_system" "system_flag" {
  environment_id = 4
  namespace      = "kube-system"
  system         = true
}
