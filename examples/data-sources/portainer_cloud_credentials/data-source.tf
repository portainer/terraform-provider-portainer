data "portainer_cloud_credentials" "aws" {
  name = "My AWS Keys"
}

output "credentials_id" {
  value = data.portainer_cloud_credentials.aws.id
}
