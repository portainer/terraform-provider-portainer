data "portainer_omni_talos_versions" "supported" {
  credential_id = portainer_cloud_credentials.omni.id
}

output "newest_talos" {
  value = reverse(data.portainer_omni_talos_versions.supported.talos_versions)[0]
}
