data "portainer_agent_versions" "fleet" {}

output "fleet_on_one_version" {
  value = length(data.portainer_agent_versions.fleet.versions) == 1
}
