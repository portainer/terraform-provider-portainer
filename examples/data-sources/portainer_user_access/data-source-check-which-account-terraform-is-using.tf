data "portainer_user_access" "me" {}

output "terraform_runs_as" {
  value = data.portainer_user_access.me.username
}
