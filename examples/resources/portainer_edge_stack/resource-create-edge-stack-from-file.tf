resource "portainer_edge_stack" "example_file" {
  name            = "nginx-edge-file"
  deployment_type = 0
  edge_groups     = [1]
  stack_file_path = "./templates/nginx.yml"
  environment = {
    FOO  = "BAR"
    FOO2 = "test"
  }
}
