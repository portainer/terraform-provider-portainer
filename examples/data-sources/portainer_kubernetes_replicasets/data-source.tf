data "portainer_kubernetes_replicasets" "web" {
  environment_id = 1
  namespace      = "default"
  deployment     = "web"
}

output "web_revisions" {
  value = {
    for rs in data.portainer_kubernetes_replicasets.web.replicasets : rs.name => rs.revision
  }
}
