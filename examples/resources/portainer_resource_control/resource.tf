resource "portainer_docker_secret" "example" {
  endpoint_id = 3
  name        = "my_secret"
  data        = base64encode("sensitive-value")
}

resource "portainer_resource_control" "secret_access" {
  resource_control_id = portainer_docker_secret.example.resource_control_id

  type                = 5 # Resource type for Docker secrets
  administrators_only = false
  public              = false
  teams               = [1]
}
