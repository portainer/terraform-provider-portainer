resource "portainer_docker_image" "large_image" {
  endpoint_id = 1
  image       = "myregistry.example.com/large-image:latest"

  timeouts {
    create = "20m"
    delete = "10m"
  }
}
