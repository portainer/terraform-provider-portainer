data "portainer_custom_template_file" "web" {
  template_id = portainer_custom_template.web.id
}

output "web_template_body" {
  value = data.portainer_custom_template_file.web.file_content
}
