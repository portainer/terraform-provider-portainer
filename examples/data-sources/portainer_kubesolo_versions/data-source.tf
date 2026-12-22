data "portainer_kubesolo_versions" "this" {}

output "kubesolo_bundled" {
  value = data.portainer_kubesolo_versions.this.bundled
}
