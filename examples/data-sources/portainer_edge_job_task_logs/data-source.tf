data "portainer_edge_job_task_logs" "nightly" {
  edge_job_id = portainer_edge_job.nightly.id
  task_id     = data.portainer_edge_job_tasks.nightly.tasks[0].id
}

output "nightly_output" {
  value = data.portainer_edge_job_task_logs.nightly.logs
}
