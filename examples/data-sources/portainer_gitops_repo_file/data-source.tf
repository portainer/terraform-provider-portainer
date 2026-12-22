data "portainer_gitops_repo_file" "compose" {
  repository_url = "https://github.com/portainer/portainer.git"
  reference      = "refs/heads/main"
  target_file    = "docker-compose.yml"
}

output "compose_content" {
  value = data.portainer_gitops_repo_file.compose.file_content
}
