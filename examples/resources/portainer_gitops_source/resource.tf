resource "portainer_gitops_source" "infra" {
  url      = "https://github.com/acme/infra.git"
  name     = "infra"
  interval = "5m"
  public   = true
}
