data "portainer_edge_job_tasks" "nightly" {
  edge_job_id = portainer_edge_job.nightly.id
}

output "tasks_with_logs" {
  value = [
    for t in data.portainer_edge_job_tasks.nightly.tasks : t.endpoint_name
    if t.logs_collected
  ]
}
