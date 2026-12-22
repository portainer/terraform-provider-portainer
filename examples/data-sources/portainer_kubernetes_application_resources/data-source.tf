data "portainer_kubernetes_application_resources" "prod" {
  environment_id = 1
}

data "portainer_kubernetes_cluster" "prod" {
  environment_id = 1
}

output "cpu_committed_vs_headroom" {
  value = "${data.portainer_kubernetes_application_resources.prod.cpu_request} cores requested, ${data.portainer_kubernetes_cluster.prod.max_cpu}m still schedulable"
}
