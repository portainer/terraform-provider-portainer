resource "portainer_container_exec" "standalone" {
  endpoint_id  = 1
  service_name = "my-nginx-container"
  command      = "nginx -v"
  user         = "root"

  timeouts {
    create = "10m"
  }
}
