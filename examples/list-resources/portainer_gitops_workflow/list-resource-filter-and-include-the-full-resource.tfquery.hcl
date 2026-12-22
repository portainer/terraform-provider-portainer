list "portainer_gitops_workflow" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "platform"
  }
}
