ephemeral "portainer_auth" "session" {
  username = var.portainer_user
  password = var.portainer_password
}

provider "restapi" {
  uri     = var.portainer_url
  headers = { Authorization = "Bearer ${ephemeral.portainer_auth.session.jwt}" }
}
