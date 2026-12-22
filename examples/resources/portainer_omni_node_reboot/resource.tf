resource "portainer_omni_node_reboot" "cp_1" {
  credential_id = portainer_cloud_credentials.omni.id
  cluster       = portainer_omni_cluster.edge_fleet.name
  node          = "cp-1"

  triggers = {
    after_upgrade = portainer_omni_cluster.edge_fleet.talos_version
  }
}
