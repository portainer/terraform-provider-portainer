resource "portainer_stack" "my_stack" {
  name            = "my-stack"
  deployment_type = "swarm"
  method          = "string"
  endpoint_id     = 1

  stack_file_content = <<-EOT
    version: "3"
    services:
      web:
        image: nginx
  EOT

  # Set to false to stop the stack, true to start it
  active = false
}
