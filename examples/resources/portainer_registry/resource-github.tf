resource "portainer_registry" "github" {
  name                     = "GitHub Registry"
  type                     = 8
  url                      = "ghcr.io"
  authentication           = true
  username                 = "your-github-username"
  password                 = "your-github-access-token"
  github_use_organisation  = true    # optional
  github_organisation_name = "myorg" # optional, but if define/exist github_use_organisation you must define also value fot this variable
}
