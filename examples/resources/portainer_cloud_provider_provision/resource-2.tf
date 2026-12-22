resource "portainer_cloud_provider_provision" "example" {
  cloud_provider = "digitalocean"

  payload = {
    credentialID      = 1
    name              = "do-cluster"
    region            = "nyc1"
    nodeCount         = 3
    nodeSize          = "s-2vcpu-4gb"
    networkID         = "1234-abcd"
    kubernetesVersion = "1.25.0"
  }

  timeouts {
    create = "45m"
  }
}
