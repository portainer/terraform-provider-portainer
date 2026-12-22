resource "portainer_registry" "proget" {
  name     = "ProGet"
  url      = "proget.example.com/example-registry"
  base_url = "proget.example.com"
  type     = 5
  username = "proget-user"
  password = "proget-password"
}
