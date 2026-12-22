resource "portainer_shared_git_credential" "github" {
  name               = "github-org"
  username           = "ci-bot"
  password           = var.git_token
  authorization_type = 1
  url_pattern        = "github.com/acme/*"
}

resource "portainer_gitops_source" "platform" {
  url                  = "https://github.com/acme/platform.git"
  git_provider         = "github"
  authentication_type  = "token"
  shared_credential_id = portainer_shared_git_credential.github.id
}
