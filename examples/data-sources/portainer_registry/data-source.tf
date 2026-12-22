data "portainer_registry" "dockerhub" {
  name = "DockerHub"
}

output "registry_url" {
  value = data.portainer_registry.dockerhub.url
}
