data "portainer_endpoint_mtls_certificate_error" "agent" {
  endpoint_id = portainer_endpoint_trust.shop_floor_3.endpoint_id
}

output "rejected_certificate_expiry" {
  value = data.portainer_endpoint_mtls_certificate_error.agent.valid_not_after
}
