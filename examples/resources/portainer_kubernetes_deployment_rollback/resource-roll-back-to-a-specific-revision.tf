data "portainer_kubernetes_replicasets" "web" {
  environment_id = 1
  namespace      = "default"
  deployment     = "web"
}

resource "portainer_kubernetes_deployment_rollback" "web_pinned" {
  environment_id  = 1
  namespace       = "default"
  deployment_name = "web"
  revision        = 3
}
