data "portainer_environment" "local" {
  name = "local"
}

data "portainer_stack" "nginx" {
  name        = "nginx-stack"
  endpoint_id = data.portainer_environment.local.id
}

output "stack_id" {
  value = data.portainer_stack.nginx.id
}
