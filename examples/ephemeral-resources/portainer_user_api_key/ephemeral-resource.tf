provider "portainer" {
  endpoint     = var.portainer_url
  api_user     = var.portainer_user
  api_password = var.portainer_password
}

ephemeral "portainer_user_api_key" "ci" {
  user_id  = 1
  password = var.portainer_password
  # description is optional: a unique "terraform-ephemeral-<timestamp>" is used when unset
}

# Hand the key to another provider for this run only.
provider "restapi" {
  uri     = var.portainer_url
  headers = { "X-API-Key" = ephemeral.portainer_user_api_key.ci.raw_api_key }
}
