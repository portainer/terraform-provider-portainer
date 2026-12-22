data "portainer_environment" "local" {
  name = "local"
}

output "environment_id" {
  value = data.portainer_environment.local.id
}
