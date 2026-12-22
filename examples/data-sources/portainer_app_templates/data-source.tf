data "portainer_app_templates" "catalogue" {}

output "available_templates" {
  value = [for t in data.portainer_app_templates.catalogue.templates : t.title]
}

# Deploy a stack straight from a catalogue template.
data "portainer_app_templates" "wordpress" {
  template_id = 12
}
