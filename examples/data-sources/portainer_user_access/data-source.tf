data "portainer_user_access" "alice" {
  user_id = 8
}

output "alice_environments" {
  value = [
    for a in data.portainer_user_access.alice.effective_access :
    "${a.endpoint_name} — ${a.role_name} (via ${a.access_location})"
  ]
}
