data "portainer_role" "all" {}

output "roles" {
  value = data.portainer_role.all.roles
}
