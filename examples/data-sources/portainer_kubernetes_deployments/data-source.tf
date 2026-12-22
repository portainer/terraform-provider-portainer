data "portainer_kubernetes_deployments" "all" {
  environment_id = 1
}

output "deployment_names" {
  value = [for d in data.portainer_kubernetes_deployments.all.deployments : "${d.namespace}/${d.name}"]
}
