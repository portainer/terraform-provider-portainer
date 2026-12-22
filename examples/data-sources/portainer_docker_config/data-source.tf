data "portainer_docker_config" "app_cfg" {
  endpoint_id = 1
  name        = "app-v1-config"
}

output "config_id" {
  value = data.portainer_docker_config.app_cfg.id
}
