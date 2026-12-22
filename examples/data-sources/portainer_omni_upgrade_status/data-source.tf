data "portainer_omni_upgrade_status" "talos" {
  credential_id = portainer_cloud_credentials.omni.id
  cluster       = portainer_omni_cluster.edge_fleet.name
  component     = "talos"
}

output "talos_upgrade_step" {
  value = data.portainer_omni_upgrade_status.talos.step
}
