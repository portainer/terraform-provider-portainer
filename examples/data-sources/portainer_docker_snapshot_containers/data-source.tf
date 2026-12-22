data "portainer_docker_snapshot_containers" "prod" {
  endpoint_id = portainer_environment.prod.id
}

output "stopped_containers" {
  value = [for c in data.portainer_docker_snapshot_containers.prod.containers : c.names[0] if c.state != "running"]
}
