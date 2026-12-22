data "portainer_docker_secret" "db_pwd" {
  endpoint_id = 1
  name        = "db-password"
}

output "secret_id" {
  value = data.portainer_docker_secret.db_pwd.id
}
