resource "portainer_kubernetes_namespace_ingresscontrollers" "test" {
  environment_id = 1
  namespace      = "default"

  controllers {
    name         = "nginx"
    class_name   = "nginx"
    type         = "nginx"
    availability = true
    used         = true
    new          = false
  }
}
