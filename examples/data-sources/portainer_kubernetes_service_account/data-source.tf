data "portainer_kubernetes_service_account" "deployer" {
  endpoint_id = portainer_environment.prod.id
  namespace   = "apps"
  name        = "deployer"
}
