resource "portainer_cloud_provider_provision" "eks_cluster" {
  cloud_provider = "amazon"

  payload = {
    credentialID      = 1
    name              = "eks-dev"
    region            = "us-east-1"
    nodeCount         = 3
    instanceType      = "m5.large"
    amiType           = "BOTTLEROCKET_x86_64"
    nodeVolumeSize    = 20
    networkID         = "vpc-abc123"
    kubernetesVersion = "1.24"
    meta = jsonencode({
      groupId   = 1
      stackName = "eks"
      tagIds    = [1]
    })
  }
}
