resource "portainer_kubernetes_job" "example" {
  endpoint_id = 4
  namespace   = "default"
  manifest    = file("${path.module}/job.yaml")
}
