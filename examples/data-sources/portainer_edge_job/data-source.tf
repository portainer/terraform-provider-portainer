data "portainer_edge_job" "backup" {
  name = "nightly-backup"
}

output "job_id" {
  value = data.portainer_edge_job.backup.id
}
