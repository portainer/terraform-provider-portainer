resource "portainer_policy" "user_namespaces" {
  name               = "Personal namespaces"
  environment_type   = "kubernetes"
  policy_type        = "automatic-namespace-provisioning-k8s"
  environment_groups = [2]

  data = var.namespace_provisioning_data
}
