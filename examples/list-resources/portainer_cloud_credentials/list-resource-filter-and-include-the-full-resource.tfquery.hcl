list "portainer_cloud_credentials" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name           = "aws-prod"
    cloud_provider = "aws"
  }
}
