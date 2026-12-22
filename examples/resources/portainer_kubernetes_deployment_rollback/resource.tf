resource "portainer_kubernetes_deployment_rollback" "web_previous" {
  environment_id  = 1
  namespace       = "default"
  deployment_name = "web"
  revision        = 0
}
