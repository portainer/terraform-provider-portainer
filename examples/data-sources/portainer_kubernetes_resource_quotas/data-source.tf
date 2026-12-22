data "portainer_kubernetes_resource_quotas" "default" {
  environment_id = 1
  namespace      = "default"
}

output "quota_limits" {
  value = {
    for q in data.portainer_kubernetes_resource_quotas.default.resource_quotas : q.name => q.hard
  }
}

output "cpu_headroom" {
  value = {
    for q in data.portainer_kubernetes_resource_quotas.default.resource_quotas :
    q.name => "${lookup(q.used, "limits.cpu", "0")} of ${lookup(q.hard, "limits.cpu", "unlimited")}"
  }
}
