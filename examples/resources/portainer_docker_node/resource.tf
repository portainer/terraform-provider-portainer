resource "portainer_docker_node" "example" {
  endpoint_id  = 1
  node_id      = "wna048ajhbc1n1t5ispvf6mvg"
  version      = 4869
  name         = "node-name"
  availability = "active"
  role         = "manager"

  labels = {
    foo = "barrerun"
  }
}
