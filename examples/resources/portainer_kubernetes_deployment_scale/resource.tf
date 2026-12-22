resource "portainer_kubernetes_deployment_scale" "web" {
  environment_id  = 1
  namespace       = "default"
  deployment_name = "web"
  replicas        = 3
}

output "web_ready_replicas" {
  value = portainer_kubernetes_deployment_scale.web.ready_replicas
}
