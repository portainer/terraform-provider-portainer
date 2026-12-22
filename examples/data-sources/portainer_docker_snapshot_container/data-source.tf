data "portainer_docker_snapshot_container" "web" {
  endpoint_id  = portainer_environment.prod.id
  container_id = "abc123"
}
