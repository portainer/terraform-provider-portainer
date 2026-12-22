resource "portainer_stack" "example" {
  name            = "my-stack"
  deployment_type = "standalone"
  method          = "string"
  endpoint_id     = 1

  stack_file_content = <<-EOT
    version: "3"
    services:
      web:
        image: nginx
  EOT

  timeouts {
    create = "15m"
    update = "15m"
    delete = "3m"
  }
}
