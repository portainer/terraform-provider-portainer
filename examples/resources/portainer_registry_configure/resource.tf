resource "portainer_registry" "harbor" {
  name = "harbor"
  url  = "registry.example.com"
  type = 3
}

resource "portainer_registry_configure" "harbor" {
  registry_id    = portainer_registry.harbor.id
  authentication = true
  username       = "robot$ci"
  password       = var.registry_password
  tls            = true
  tls_ca_cert    = file("ca.pem")
}
