data "portainer_custom_template" "web_app" {
  title = "Standard Web App"
}

output "template_id" {
  value = data.portainer_custom_template.web_app.id
}
