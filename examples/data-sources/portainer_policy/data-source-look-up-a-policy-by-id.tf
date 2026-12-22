data "portainer_policy" "example" {
  policy_id = 42
}

output "policy_name" {
  value = data.portainer_policy.example.name
}
