resource "portainer_kubernetes_scoped_kubeconfig" "ci" {
  environment_id  = 4
  namespaces      = ["team-a", "team-b"]
  include_secrets = false
  expiry_seconds  = 86400 # 1 day
  description     = "CI read access"
}

resource "local_sensitive_file" "kubeconfig" {
  content  = portainer_kubernetes_scoped_kubeconfig.ci.kubeconfig
  filename = "${path.module}/ci.kubeconfig"
}
