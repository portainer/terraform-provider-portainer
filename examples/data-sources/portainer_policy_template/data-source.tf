data "portainer_policy_template" "security_baseline" {
  name = "Security Baseline"
}

output "template_data" {
  value = data.portainer_policy_template.security_baseline.data
}
