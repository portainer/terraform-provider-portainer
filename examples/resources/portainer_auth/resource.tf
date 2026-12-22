resource "portainer_auth" "login" {
  username = "admin"
  password = "password"
}

output "jwt_token" {
  value     = portainer_auth.login.jwt
  sensitive = true
}
