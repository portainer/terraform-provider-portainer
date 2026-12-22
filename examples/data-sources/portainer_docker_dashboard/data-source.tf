data "portainer_docker_dashboard" "prod" {
  environment_id = 1
}

output "unhealthy_containers" {
  value = data.portainer_docker_dashboard.prod.containers_unhealthy
}
