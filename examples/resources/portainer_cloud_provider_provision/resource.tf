resource "portainer_cloud_provider_provision" "do_cluster" {
  cloud_provider = "digitalocean"

  payload = {
    credentialID      = 1
    name              = "do-dev-cluster"
    region            = "nyc1"
    nodeCount         = 3
    nodeSize          = "s-2vcpu-4gb"
    networkID         = "1234-abcd"
    kubernetesVersion = "1.25.0"
    meta = jsonencode({
      customTemplateID = 0
      groupId          = 1
      stackName        = "dev"
      tagIds           = [1]
    })
  }
}
