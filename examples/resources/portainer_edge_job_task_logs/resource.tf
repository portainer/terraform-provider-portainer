data "portainer_edge_job_tasks" "nightly" {
  edge_job_id = portainer_edge_job.nightly.id
}

resource "portainer_edge_job_task_logs" "collect" {
  edge_job_id = portainer_edge_job.nightly.id
  task_id     = data.portainer_edge_job_tasks.nightly.tasks[0].id
}
