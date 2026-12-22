data "portainer_gitops_source_connection" "infra" {
  source_id = portainer_gitops_source.infra.id
}

output "infra_reachable" {
  value = data.portainer_gitops_source_connection.infra.success
}
