list "portainer_docker_secret" "selected" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = 1
    name        = "db-password"
  }
}
