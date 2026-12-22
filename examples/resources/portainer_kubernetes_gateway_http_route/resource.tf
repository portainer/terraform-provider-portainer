resource "portainer_kubernetes_gateway_http_route" "app" {
  environment_id = 4
  namespace      = "web"
  name           = "app"
  hostnames      = ["app.example.com"]

  parent_ref {
    name         = portainer_kubernetes_gateway.edge.name
    section_name = "http"
  }

  rule {
    match {
      path_type  = "PathPrefix"
      path_value = "/api"
    }

    filter {
      type = "RequestHeaderModifier"
      request_header_modifier {
        set {
          name  = "x-forwarded-by"
          value = "gateway"
        }
        remove = ["x-debug"]
      }
    }

    backend_ref {
      name = "api"
      port = 8080
    }
  }

  # Plain HTTP to HTTPS redirect for everything else.
  rule {
    filter {
      type = "RequestRedirect"
      request_redirect {
        scheme      = "https"
        status_code = 301
      }
    }
  }
}
