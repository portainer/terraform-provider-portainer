data "portainer_kubesolo_config" "edge" {
  environment_id = portainer_environment.kubesolo.id
}

output "kubesolo_version" {
  value = data.portainer_kubesolo_config.edge.version
}
