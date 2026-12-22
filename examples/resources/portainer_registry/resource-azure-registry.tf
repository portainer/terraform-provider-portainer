resource "portainer_registry" "azure" {
  name     = "Azure"
  url      = "myproject.azurecr.io"
  type     = 2
  username = "azure-user"
  password = "azure-password"
}
