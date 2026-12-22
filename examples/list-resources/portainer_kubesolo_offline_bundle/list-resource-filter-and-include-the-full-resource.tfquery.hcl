list "portainer_kubesolo_offline_bundle" "selected" {
  provider         = portainer
  include_resource = true

  config {
    arch = "amd64"
    libc = "glibc"
  }
}
