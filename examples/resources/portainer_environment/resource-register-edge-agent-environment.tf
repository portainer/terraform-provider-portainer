resource "portainer_environment" "edge_env" {
  name                = "Edge Device"
  environment_address = "https://portainer.example.com:9443"
  type                = 4
}

output "edge_key" {
  value     = portainer_environment.edge_env.edge_key
  sensitive = true
}

output "edge_id" {
  value = portainer_environment.edge_env.edge_id
}
