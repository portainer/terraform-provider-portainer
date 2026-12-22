resource "portainer_helm_user_repository" "bitnami" {
  user_id = 1
  url     = "https://charts.bitnami.com/bitnami"
}
