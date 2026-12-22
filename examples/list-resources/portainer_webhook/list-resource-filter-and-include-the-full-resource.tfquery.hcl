list "portainer_webhook" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    resource_id = "my-service-id"
  }
}
