resource "portainer_registry" "ecr" {
  name           = "AWS ECR"
  url            = "123456789.dkr.ecr.us-east-1.amazonaws.com"
  type           = 7
  authentication = true
  username       = "aws-access-key"
  password       = "aws-secret-key"
  aws_region     = "us-east-1"
}
