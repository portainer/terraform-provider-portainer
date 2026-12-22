data "portainer_omni_machine_logs" "cp_1" {
  credential_id = portainer_cloud_credentials.omni.id
  machine_name  = "cp-1"
}

output "machine_logs" {
  value = data.portainer_omni_machine_logs.cp_1.logs
}
