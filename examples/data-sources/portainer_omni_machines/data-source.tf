data "portainer_omni_machines" "all" {
  credential_id = portainer_cloud_credentials.omni.id
}

output "unallocated_machines" {
  value = [for m in data.portainer_omni_machines.all.machines : m.machine_name if m.cluster == ""]
}
