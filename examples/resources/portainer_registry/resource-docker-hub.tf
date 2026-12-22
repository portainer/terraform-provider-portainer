resource "portainer_registry" "dockerhub" {
  name     = "DockerHub"
  type     = 6
  url      = "docker.io"
  username = "docker-user"
  password = "docker-access-token"
}
