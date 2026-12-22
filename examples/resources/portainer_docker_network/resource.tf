resource "portainer_docker_network" "bridge_network" {
  endpoint_id = 1
  name        = "new-bridge-network"
}
