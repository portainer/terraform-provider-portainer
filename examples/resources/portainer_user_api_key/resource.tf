resource "portainer_user_api_key" "terraform" {
  user_id     = portainer_user.ci.id
  description = "terraform"
  password    = var.ci_user_password
}

output "ci_api_key" {
  value     = portainer_user_api_key.terraform.raw_api_key
  sensitive = true
}
