resource "portainer_environment" "kubesolo" {
  # ...
  delete_cluster_on_destroy = true

  timeouts {
    delete = "30m"
  }
}
