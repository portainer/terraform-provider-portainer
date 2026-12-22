data "portainer_kubernetes_gateway_classes" "all" {
  environment_id = 4
}

resource "portainer_kubernetes_gateway" "edge" {
  environment_id = 4
  namespace      = "web"
  name           = "edge"
  class_name     = data.portainer_kubernetes_gateway_classes.all.gateway_classes[0].name

  listener {
    name     = "http"
    port     = 80
    protocol = "HTTP"
    hostname = "*.example.com"
  }

  labels = {
    team = "web"
  }
}
