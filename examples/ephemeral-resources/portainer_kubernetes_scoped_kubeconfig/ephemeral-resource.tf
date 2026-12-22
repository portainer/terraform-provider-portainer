ephemeral "portainer_kubernetes_scoped_kubeconfig" "reader" {
  environment_id = 4
  expiry_seconds = 3600
  namespaces     = ["default", "monitoring"]
  description    = "terraform run"
}

provider "kubernetes" {
  # Read the kubeconfig from the ephemeral value, e.g. via yamldecode().
  host  = yamldecode(ephemeral.portainer_kubernetes_scoped_kubeconfig.reader.kubeconfig).clusters[0].cluster.server
  token = yamldecode(ephemeral.portainer_kubernetes_scoped_kubeconfig.reader.kubeconfig).users[0].user.token
}
