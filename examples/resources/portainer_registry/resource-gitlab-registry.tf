resource "portainer_registry" "gitlab" {
  name         = "GitLab Registry"
  url          = "registry.gitlab.com"
  type         = 4
  username     = "gitlab-user"
  password     = "gitlab-acces-token"
  instance_url = "https://gitlab.com"
}
