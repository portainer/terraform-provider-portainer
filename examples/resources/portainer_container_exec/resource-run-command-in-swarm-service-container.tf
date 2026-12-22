resource "portainer_container_exec" "swarm_exec" {
  endpoint_id  = 2
  service_name = "my-service-name"
  command      = "ls -la /etc"
  user         = "root"
  mode         = "swarm"
}
