resource "portainer_registry" "gitlab_project" {
  name                = "GitLab acme/app"
  url                 = "registry.gitlab.com"
  type                = 4
  username            = "gitlab-user"
  password            = "gitlab-access-token"
  instance_url        = "https://gitlab.com"
  gitlab_project_id   = 1234
  gitlab_project_path = "acme/app"
}
