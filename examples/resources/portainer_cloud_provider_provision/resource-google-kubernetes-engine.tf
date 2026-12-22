resource "portainer_cloud_provider_provision" "gke_cluster" {
  cloud_provider = "gke"

  payload = {
    credentialID      = 1
    name              = "gke-dev"
    region            = "us-central1"
    nodeCount         = 3
    nodeSize          = "e2-standard-2"
    cpu               = 2
    ram               = 4
    hdd               = 100
    networkID         = "gke-vpc"
    kubernetesVersion = "1.25"
    meta = jsonencode({
      groupId   = 1
      stackName = "gke"
      tagIds    = [1]
    })
  }
}
