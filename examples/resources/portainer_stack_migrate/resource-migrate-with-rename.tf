resource "portainer_stack_migrate" "move_renamed" {
  stack_id           = 5
  target_endpoint_id = 2
  stack_name         = "my-stack-production"
}
