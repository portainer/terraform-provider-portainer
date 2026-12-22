data "portainer_kubernetes_endpoints" "all" {
  endpoint_id = portainer_environment.prod.id
}

output "services_with_no_backends" {
  value = [
    for e in data.portainer_kubernetes_endpoints.all.endpoints : "${e.namespace}/${e.name}"
    if length(e.addresses) == 0
  ]
}
