data "portainer_kubernetes_crd" "cert_manager" {
  environment_id = 1
  name           = "certificates.cert-manager.io"
}

output "crd_scope" {
  value = data.portainer_kubernetes_crd.cert_manager.crds[0].scope
}
