resource "meu_portainer_environment" "docker_tls" {
  name                = "Docker over TLS"
  environment_address = "tcp://192.168.1.100:2376"
  public_ip           = "docker-tls.example.com"
  type                = 1
  group_id            = 1

  tls_enabled     = true
  tls_skip_verify = false

  tls_ca_cert = vault_pki_secret_backend_cert.portainer_client.ca_chain
  tls_cert    = vault_pki_secret_backend_cert.portainer_client.certificate
  tls_key     = tls_private_key.portainer_client.private_key_pem
}
