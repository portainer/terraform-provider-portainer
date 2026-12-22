resource "portainer_custom_template" "example_git" {
  title                = "nginx-git"
  description          = "From Git"
  note                 = "Git-based template"
  platform             = 1
  type                 = 2
  repository_url       = "https://github.com/example/repo"
  repository_username  = "gituser"
  repository_password  = "supersecret"
  repository_reference = "refs/heads/main"
  compose_file_path    = "docker-compose.yml"
  tlsskip_verify       = false
}
