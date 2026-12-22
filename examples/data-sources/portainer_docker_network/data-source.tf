data "portainer_docker_network" "my_network" {
  endpoint_id = 1
  name        = "frontend-network"
}

output "network_id" {
  value = data.portainer_docker_network.my_network.id
}
