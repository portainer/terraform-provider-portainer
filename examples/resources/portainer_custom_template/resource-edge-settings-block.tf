resource "portainer_custom_template" "edge" {
  title         = "edge-web"
  description   = "Edge web stack"
  note          = "Edge template"
  platform      = 1
  type          = 2
  edge_template = true
  file_content  = file("docker-compose.yml")

  edge_settings {
    retry_deploy  = true
    retry_period  = 300
    relative_path = "/opt/edge"
    stagger_config {
      stagger_option  = "parallel"
      parallel_option = "fixed"
      device_number   = 5
    }
  }
}
