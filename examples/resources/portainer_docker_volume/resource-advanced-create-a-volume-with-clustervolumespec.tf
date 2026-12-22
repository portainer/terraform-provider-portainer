resource "portainer_docker_volume" "clustered" {
  endpoint_id = 1
  name        = "shared-data"
  driver      = "custom"

  cluster_volume_spec {
    group = "analytics"

    access_mode {
      scope   = "single"
      sharing = "none"
      mount_volume = {
        path = "/mnt/data"
      }
    }

    secrets {
      key    = "vol-cred"
      secret = "secret-ref"
    }

    accessibility_requirements {
      requisite {
        property1 = "ssd"
        property2 = "zone-a"
      }
      preferred {
        property1 = "nvme"
        property2 = "zone-b"
      }
    }

    capacity_range {
      required_bytes = 1000000000
      limit_bytes    = 5000000000
    }

    availability = "active"
  }
}
