resource "portainer_docker_network" "network_with_ipam" {
  endpoint_id = 1
  name        = "new-ipam-network"
  driver      = "bridge"
  attachable  = true
  ipam_driver = "default"

  ipam_config {
    subnet   = "192.168.100.0/24"
    gateway  = "192.168.100.1"
    ip_range = "192.168.100.0/25"
  }

  ipam_options = {
    foo = "bar"
  }
}
