resource "portainer_edge_group" "static_group" {
  name    = "static-group"
  dynamic = false
}

resource "portainer_edge_job" "file_job" {
  name            = "job-from-file"
  cron_expression = "0 12 * * *"
  edge_groups     = [portainer_edge_group.static_group.id]
  endpoints       = [2]
  recurring       = false
  file_path       = "scripts/my-job.sh"
}
