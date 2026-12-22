resource "portainer_edge_stack" "example_string" {
  name               = "nginx-edge-string"
  deployment_type    = 0 # 0 = Compose, 1 = Kubernetes
  edge_groups        = [1]
  stack_file_content = <<-EOT
    version: "3"
    services:
      web:
        image: nginx
  EOT
  environment = {
    FOO  = "BAR"
    FOO2 = "test"
  }
}
