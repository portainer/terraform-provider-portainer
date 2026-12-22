data "portainer_omni_service_account" "check" {
  endpoint            = var.omni_endpoint
  service_account_key = var.omni_service_account_key
}
