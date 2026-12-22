resource "portainer_stack" "app_with_registries" {
  name               = "app-with-custom-registries"
  deployment_type    = "standalone"
  method             = "string"
  endpoint_id        = 1
  stack_file_content = file("./docker-compose.yml")

  # List of Portainer registry IDs allowed for this stack
  registries = [12, 15]
}
