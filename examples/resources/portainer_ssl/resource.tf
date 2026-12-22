resource "portainer_ssl" "cert_update" {
  cert         = file("certs/server.crt")
  key          = file("certs/server.key")
  http_enabled = false
}
