list "portainer_policy" "selected" {
  provider         = portainer
  include_resource = true

  config {
    policy_type = "rbac-k8s"
  }
}
