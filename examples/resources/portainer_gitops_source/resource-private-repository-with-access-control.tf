resource "portainer_gitops_source" "apps" {
  url      = "https://github.com/acme/apps.git"
  name     = "apps"
  interval = "10m"

  username = "ci-bot"
  password = var.git_token

  public        = false
  user_accesses = [portainer_user.deployer.id]
  team_accesses = [portainer_team.platform.id]
}
