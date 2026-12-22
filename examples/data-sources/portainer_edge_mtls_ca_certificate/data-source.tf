data "portainer_edge_mtls_ca_certificate" "current" {}

output "edge_mtls_ca_certificate_expiry" {
  value = data.portainer_edge_mtls_ca_certificate.current.valid_not_after
}
