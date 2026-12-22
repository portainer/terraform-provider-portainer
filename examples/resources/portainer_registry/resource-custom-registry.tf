resource "portainer_registry" "custom" {
  name           = "Custom Registry"
  url            = "your-registry.example.com"
  type           = 3
  authentication = false
}
