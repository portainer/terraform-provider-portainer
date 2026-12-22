data "portainer_kubernetes_namespace_access" "team_a" {
  endpoint_id  = 4
  namespace_id = "team-a"
}

output "users_with_access" {
  value = [for u in data.portainer_kubernetes_namespace_access.team_a.user_access : u.user_id]
}
