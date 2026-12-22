data "portainer_docker_node" "worker1" {
  endpoint_id = 1
  hostname    = "swarm-worker-01"
}

output "node_role" {
  value = data.portainer_docker_node.worker1.role
}
