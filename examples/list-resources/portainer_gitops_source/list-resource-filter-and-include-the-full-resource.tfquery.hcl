list "portainer_gitops_source" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "infra"
  }
}
