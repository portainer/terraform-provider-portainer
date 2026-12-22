data "portainer_observability_environment" "prod" {
  environment_id = 3
}

output "observability_url" {
  value = data.portainer_observability_environment.prod.enabled ? data.portainer_observability_environment.prod.url : null
}
