resource "portainer_stack_migrate" "move" {
  stack_id           = 5
  target_endpoint_id = 2
}
