resource "portainer_policy" "k8s_rbac" {
  name               = "Production RBAC"
  environment_type   = "kubernetes"
  policy_type        = "rbac-k8s"
  environment_groups = [1, 2]
  allow_override     = false

  data = jsonencode({
    roles = ["viewer"]
  })
}
