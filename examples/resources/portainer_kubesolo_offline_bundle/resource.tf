data "portainer_kubesolo_versions" "this" {}

resource "portainer_kubesolo_offline_bundle" "amd64" {
  name      = "kubesolo-${data.portainer_kubesolo_versions.this.bundled}-linux-amd64-offline.tar.gz"
  file_path = "${path.module}/kubesolo-${data.portainer_kubesolo_versions.this.bundled}-linux-amd64-offline.tar.gz"
}
