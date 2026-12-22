data "portainer_current_user_authorizations" "prod" {
  endpoint_id = portainer_environment.prod.id
}

output "can_manage_prod" {
  value = contains(data.portainer_current_user_authorizations.prod.authorizations, "EndpointResourcesAccess")
}
