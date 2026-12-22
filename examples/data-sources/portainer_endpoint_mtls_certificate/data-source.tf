data "portainer_endpoint_mtls_certificate" "agent" {
  endpoint_id = portainer_endpoint_trust.shop_floor_3.endpoint_id
}

output "active_certificate_expiry" {
  value = data.portainer_endpoint_mtls_certificate.agent.valid_not_after
}
