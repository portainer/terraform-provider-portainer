provider "portainer" {
  endpoint     = var.portainer_url
  api_user     = var.username
  api_password = var.password
}

data "portainer_user" "self" {
  username = var.username
}

resource "portainer_user_api_key" "key" {
  user_id     = tonumber(data.portainer_user.self.id)
  description = "ci"
  password    = var.password
}
