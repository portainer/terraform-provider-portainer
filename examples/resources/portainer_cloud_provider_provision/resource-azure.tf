resource "portainer_cloud_provider_provision" "aks_cluster" {
  cloud_provider = "azure"

  payload = {
    credentialID      = 1
    name              = "aks-dev"
    region            = "eastus"
    nodeCount         = 3
    nodeSize          = "Standard_DS2_v2"
    networkID         = "vnet-subnet"
    dnsPrefix         = "aksdns"
    resourceGroup     = "rg-dev"
    resourceGroupName = "rg-dev"
    poolName          = "default"
    tier              = "standard"
    kubernetesVersion = "1.24.0"
    meta = jsonencode({
      groupId   = 1
      stackName = "aks"
      tagIds    = [1]
    })
  }
}
