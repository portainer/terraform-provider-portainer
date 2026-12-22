resource "portainer_shared_git_credential" "github_org" {
  name        = "github-org"
  username    = "git-user"
  password    = "ghp_xxxxxxxxxxxxxxxxxxxx"
  url_pattern = "github.com/portainer/*"
}
