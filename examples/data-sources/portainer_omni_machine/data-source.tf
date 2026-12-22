data "portainer_omni_machine" "cp_1" {
  credential_id = portainer_cloud_credentials.omni.id
  machine_name  = "cp-1"
}

output "system_disk" {
  value = one([for d in data.portainer_omni_machine.cp_1.block_devices : d.linux_name if d.system_disk])
}
