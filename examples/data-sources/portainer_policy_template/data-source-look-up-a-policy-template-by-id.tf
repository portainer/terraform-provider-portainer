data "portainer_policy_template" "example" {
  template_id = "security-k8s-baseline"
}

output "template_name" {
  value = data.portainer_policy_template.example.name
}
