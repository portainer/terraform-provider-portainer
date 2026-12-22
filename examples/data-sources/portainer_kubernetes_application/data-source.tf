data "portainer_kubernetes_application" "web" {
  endpoint_id = portainer_environment.prod.id
  namespace   = "apps"
  name        = "web"
}

output "web_pods_missing" {
  value = data.portainer_kubernetes_application.web.total_pods - data.portainer_kubernetes_application.web.running_pods
}
