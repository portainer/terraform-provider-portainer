data "portainer_edge_configuration" "base_config" {
  name = "base-security-policy"
}

output "config_id" {
  value = data.portainer_edge_configuration.base_config.id
}
