resource "portainer_docker_network" "bridge_network_with_configuration" {
  endpoint_id = 1
  name        = "new-bridge-network-with-configuration"
  attachable  = true

  options = {
    "com.docker.network.bridge.enable_icc"           = "true"
    "com.docker.network.bridge.enable_ip_masquerade" = "true"
  }

  labels = {
    "env"     = "test"
    "project" = "terraform"
  }
}
