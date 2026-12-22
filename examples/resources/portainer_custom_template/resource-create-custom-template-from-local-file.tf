resource "portainer_custom_template" "example_file" {
  title       = "nginx-file"
  description = "Template from file"
  note        = "Note here"
  platform    = 1
  type        = 2
  file_path   = "./templates/nginx.yml"
}
