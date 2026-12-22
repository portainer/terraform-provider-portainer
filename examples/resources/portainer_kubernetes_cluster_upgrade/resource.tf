resource "portainer_kubernetes_cluster_upgrade" "example" {
  endpoint_id = portainer_environment.prod.id

  triggers = {
    run_at = timestamp()
  }
}
