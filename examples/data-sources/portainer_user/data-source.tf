data "portainer_user" "azure_user" {
  username = "employee@mycompany.onmicrosoft.com"
}

output "user_id" {
  value = data.portainer_user.azure_user.id
}
