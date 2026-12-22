resource "portainer_stack_associate" "example" {
  stack_id         = 12
  endpoint_id      = 1
  swarm_id         = "jpofkc0i9uo9wtx1zesuk649w"
  orphaned_running = true
}
