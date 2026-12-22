data "portainer_policy_conflicts" "baseline" {
  policy_json = jsonencode({
    name                = "baseline-v2"
    environmentGroupIds = [portainer_endpoint_group.shops.id]
  })
}

output "policy_would_conflict_with" {
  value = [for c in data.portainer_policy_conflicts.baseline.conflicts : c.existing_policy_name]
}
