resource "portainer_kubernetes_ingresscontrollers" "test" {
  environment_id = 1

  controllers {
    name         = "nginx"
    class_name   = "nginx"
    type         = "nginx"
    availability = true
    used         = true
    new          = false
  }
}
