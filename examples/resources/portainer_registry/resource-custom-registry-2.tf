resource "portainer_registry" "custom_auth" {
  name           = "Custom Registry"
  url            = "your-registry.example.com"
  type           = 3
  authentication = true
  username       = "custom-registry-user"
  password       = "custom-registry-password"
}
