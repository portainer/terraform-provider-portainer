output "rollouts_in_progress" {
  value = [
    for d in data.portainer_kubernetes_deployments.all.deployments : "${d.namespace}/${d.name}"
    if d.observed_generation < d.generation || d.ready_replicas < d.replicas
  ]
}
