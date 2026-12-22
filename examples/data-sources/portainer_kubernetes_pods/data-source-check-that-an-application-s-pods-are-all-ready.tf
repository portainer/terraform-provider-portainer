data "portainer_kubernetes_pods" "web" {
  environment_id = 1
  namespace      = "default"
  label_selector = "app=web"
}

output "web_pods_ready" {
  value = alltrue([for p in data.portainer_kubernetes_pods.web.pods : p.ready])
}
