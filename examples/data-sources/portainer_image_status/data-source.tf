data "portainer_image_status" "web" {
  kind        = "container"
  endpoint_id = portainer_environment.prod.id
  resource_id = "abc123"
}

data "portainer_image_status" "stack" {
  kind        = "stack"
  resource_id = portainer_stack.web.id
}
