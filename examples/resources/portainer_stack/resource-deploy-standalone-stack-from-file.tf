resource "portainer_stack" "standalone_file" {
  name            = "your-standalone-file"
  deployment_type = "standalone"
  method          = "file"
  endpoint_id     = 1
  stack_file_path = "./docker-compose.yml"

  env {
    name  = "MY_VAR"
    value = "value"
  }
}
