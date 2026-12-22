data "portainer_docker_volume" "data" {
  endpoint_id = 1
  name        = "db-data"
}

output "volume_mount" {
  value = data.portainer_docker_volume.data.mount_point
}
