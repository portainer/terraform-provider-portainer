resource "portainer_edge_stack" "example" {
  name               = "nginx-edge"
  deployment_type    = 0
  edge_groups        = [1]
  stack_file_content = <<-EOT
    version: "3"
    services:
      web:
        image: nginx
  EOT

  timeouts {
    create = "30m"
    update = "30m"
    delete = "20m"
  }
}
