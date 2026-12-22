resource "portainer_registry" "github_custom" {
  name           = "GitHub Registry"
  url            = "ghcr.io"
  type           = 3
  authentication = true
  username       = "your-github-username"
  password       = "your-github-access-token"
}
