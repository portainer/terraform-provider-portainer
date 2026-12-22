data "portainer_kubernetes_config" "prod" {
  environment_ids = [1, 2]
}

resource "local_sensitive_file" "kubeconfig" {
  filename = "${path.module}/kubeconfig.yaml"
  content  = data.portainer_kubernetes_config.prod.kubeconfig
}
