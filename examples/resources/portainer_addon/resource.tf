resource "portainer_addon" "portal" {
  addon_id = "portal-template"
  version  = "1.2.3"

  values = jsonencode({
    ingress = {
      enabled = true
      host    = "apps.example.com"
    }
    replicas = 2
  })
}
