data "portainer_policy" "k8s_rbac" {
  name = "Production RBAC"
}

output "policy_id" {
  value = data.portainer_policy.k8s_rbac.id
}
