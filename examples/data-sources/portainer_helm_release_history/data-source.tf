data "portainer_helm_release_history" "history" {
  endpoint_id  = 1
  release_name = "my-release"
  namespace    = "default"
}

output "release_revisions" {
  value = data.portainer_helm_release_history.history.revisions
}
