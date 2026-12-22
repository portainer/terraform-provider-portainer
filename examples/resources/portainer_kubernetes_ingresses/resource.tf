resource "portainer_kubernetes_ingresses" "example" {
  environment_id = 4
  namespace      = "default"
  name           = "example-ingress"
  class_name     = "nginx"

  annotations = {
    "nginx.ingress.kubernetes.io/rewrite-target" = "/"
  }

  labels = {
    "app" = "frontend"
  }

  hosts = ["example.com"]

  tls {
    hosts       = ["example.com"]
    secret_name = "example-tls"
  }

  paths {
    host         = "example.com"
    path         = "/"
    path_type    = "Prefix"
    port         = 80
    service_name = "frontend-service"
  }
}
