resource "portainer_kubernetes_delete_object" "remove_services" {
  environment_id = 4
  resource_type  = "services"
  namespace      = "default"
  names          = ["service-name-1"]
}
