resource "portainer_docker_plugin" "rclone" {
  endpoint_id   = 3
  remote        = "rclone/docker-volume-rclone"
  name          = "rclone"
  enable        = true
  registry_auth = "e30=" # base64-encoded {}

  settings {
    name  = "network"
    value = ["host"]
  }

  settings {
    name  = "mount"
    value = ["/var/lib/docker-plugins/rclone/config"]
  }

  settings {
    name  = "mount"
    value = ["/var/lib/docker-plugins/rclone/cache"]
  }

  settings {
    name  = "device"
    value = ["/dev/fuse"]
  }

  settings {
    name  = "capabilities"
    value = ["CAP_SYS_ADMIN"]
  }
}
