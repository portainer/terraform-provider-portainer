ephemeral "portainer_kubernetes_config" "all" {
  environment_ids = [4, 5]
}

locals {
  kubeconfig = yamldecode(ephemeral.portainer_kubernetes_config.all.kubeconfig)
}

provider "kubernetes" {
  host     = local.kubeconfig.clusters[0].cluster.server
  token    = local.kubeconfig.users[0].user.token
  insecure = true
}
