data "portainer_docker_snapshot" "prod" {
  endpoint_id = portainer_environment.prod.id
}
