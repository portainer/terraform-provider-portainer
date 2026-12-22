data "portainer_kubernetes_gpu" "prod" {
  endpoint_id = portainer_environment.prod.id
}

output "gpu_workloads_stuck" {
  value = [
    for w in data.portainer_kubernetes_gpu.prod.workloads : w.pod_name
    if w.scheduling_issue != ""
  ]
}
