import {
  to = portainer_kubernetes_volume.example
  identity = {
    endpoint_id = 1
    namespace   = "default"
    type        = "persistent-volume-claim"
    name        = "my-pvc"
  }
}
