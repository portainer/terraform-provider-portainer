resource "portainer_endpoint_service_update" "force_update_some_service" {
  endpoint_id  = 1
  service_name = "my-name_service"
  pull_image   = true
}
