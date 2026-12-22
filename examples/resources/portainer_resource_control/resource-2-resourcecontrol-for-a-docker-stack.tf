resource "portainer_stack" "standalone" {
  name            = "my-stack"
  deployment_type = "standalone"
  method          = "file"
  endpoint_id     = 3

  stack_file_path = "${path.module}/docker-compose.yml"
}

resource "portainer_resource_control" "stack_access" {
  resource_id         = portainer_stack.standalone.id
  type                = 6 # Stack
  administrators_only = false
  public              = false
  teams               = [8]
  users               = []
}
