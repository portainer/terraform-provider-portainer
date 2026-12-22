data "portainer_endpoint_group" "production" {
  name = "Production"
}

output "group_id" {
  value = data.portainer_endpoint_group.production.id
}
