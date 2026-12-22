data "portainer_system" "this" {}

# Only manage a deployment's scale where the native API exists.
resource "portainer_kubernetes_deployment_scale" "web" {
  count = tonumber(split(".", data.portainer_system.this.server_version)[1]) >= 45 ? 1 : 0

  environment_id  = 1
  namespace       = "prod"
  deployment_name = "web"
  replicas        = 3
}

output "portainer_scale" {
  value = "${data.portainer_system.this.agents} agents, ${data.portainer_system.this.edge_agents} edge agents, ${data.portainer_system.this.nodes} nodes"
}
