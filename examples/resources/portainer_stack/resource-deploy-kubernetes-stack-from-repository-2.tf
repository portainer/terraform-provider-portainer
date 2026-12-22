resource "portainer_stack" "k8s_repo_ephemeral" {
  name            = "kube-stack"
  deployment_type = "kubernetes"
  method          = "repository"
  endpoint_id     = 2

  # Ephemeral (write-only) Git credentials
  repository_url_wo      = "https://github.com/example/private-repo"
  repository_username_wo = "gituser"
  repository_password_wo = "super-secret-token"
  repository_wo_version  = 1

  repository_reference_name = "refs/heads/main"
  file_path_in_repository   = "kube.yaml"
  namespace                 = "default"
  compose_format            = true
  additional_files = [
    "some-other-file.yaml"
  ]
}
