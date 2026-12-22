resource "portainer_stack_migrate" "move_swarm" {
  stack_id           = 5
  target_endpoint_id = 3
  swarm_id           = "jpofkc0i9uo9wtx1zesuk649w"
}
