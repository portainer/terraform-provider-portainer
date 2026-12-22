data "portainer_docker_image" "nginx" {
  endpoint_id = 1
  name        = "nginx:latest"
}

output "image_id" {
  value = data.portainer_docker_image.nginx.id
}
