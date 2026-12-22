resource "portainer_tls" "upload_cert" {
  certificate = "cert" # allowed: "ca", "cert", "key"
  folder      = "my-endpoint-folder"
  file_path   = "my-cert.pem"
}
