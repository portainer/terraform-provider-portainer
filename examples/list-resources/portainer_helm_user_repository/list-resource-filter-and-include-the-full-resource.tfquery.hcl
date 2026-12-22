list "portainer_helm_user_repository" "selected" {
  provider         = portainer
  include_resource = true

  config {
    user_id = 1
    url     = "https://charts.bitnami.com/bitnami"
  }
}
