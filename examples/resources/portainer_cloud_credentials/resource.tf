resource "portainer_cloud_credentials" "example" {
  name           = "example-aws-creds"
  cloud_provider = "aws"

  credentials = {
    accessKeyId     = "your-access-key"
    secretAccessKey = "your-secret-key"
    region          = "eu-central-1"
  }
}
