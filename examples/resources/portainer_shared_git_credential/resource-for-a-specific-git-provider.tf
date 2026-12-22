resource "portainer_shared_git_credential" "gitlab" {
  name               = "gitlab-org"
  username           = "git-user"
  password           = "glpat-xxxxxxxxxxxxxxxxxxxx"
  authorization_type = 1
  url_pattern        = "gitlab.com/my-org/*"
  git_provider       = 2 # GitLab
}
