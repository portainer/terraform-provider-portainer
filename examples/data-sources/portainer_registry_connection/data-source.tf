data "portainer_registry_connection" "harbor" {
  url           = "registry.example.com"
  type          = 3
  username      = "robot$ci"
  password      = var.registry_password
  tls           = true
  fail_on_error = true
}
