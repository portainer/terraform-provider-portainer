resource "portainer_environment" "aci" {
  name                                = "Azure"
  environment_address                 = "https://management.azure.com"
  type                                = 3
  azure_application_id                = var.azure_app_id
  azure_tenant_id                     = var.azure_tenant_id
  azure_authentication_key_wo         = var.azure_client_secret
  azure_authentication_key_wo_version = 1
}
