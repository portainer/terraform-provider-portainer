resource "portainer_edge_group" "static_group" {
  name    = "static-group"
  dynamic = false
}

resource "portainer_edge_job" "string_job" {
  name            = "job-from-string"
  cron_expression = "0 * * * *"
  edge_groups     = [portainer_edge_group.static_group.id]
  endpoints       = [2]
  recurring       = true
  file_content    = <<-EOT
    echo "Hello from string job!"
  EOT
}
