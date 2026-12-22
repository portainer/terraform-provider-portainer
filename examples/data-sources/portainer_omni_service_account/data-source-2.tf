data "portainer_omni_service_account" "check" {
  endpoint            = var.omni_endpoint
  service_account_key = var.omni_service_account_key
  fail_on_error       = false
}

output "omni_credential_valid" {
  value = data.portainer_omni_service_account.check.valid
}
