data "portainer_gitops_repo_refs" "example" {
  repository_url = "https://github.com/portainer/portainer.git"
}

output "git_refs" {
  value = data.portainer_gitops_repo_refs.example.refs
}
