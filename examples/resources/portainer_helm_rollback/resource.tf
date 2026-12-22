resource "portainer_helm_rollback" "rollback" {
  endpoint_id  = 1
  release_name = "my-release"
  namespace    = "default"
  revision     = 3
}
