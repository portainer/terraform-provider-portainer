data "portainer_kubernetes_pods" "not_running" {
  environment_id = 1
  field_selector = "status.phase!=Running"
}

output "unhealthy_pods" {
  value = [
    for p in data.portainer_kubernetes_pods.not_running.pods : "${p.namespace}/${p.name} (${p.phase})"
  ]
}
