resource "portainer_kubernetes_namespace" "test" {
  environment_id = 4
  name           = "testest"
  owner          = "terraform-test"

  annotations = {
    "owner" = "terraform"
    "env"   = "test"
  }

  resource_quota = {
    cpu            = "800m"  # CE only
    memory         = "129Mi" # CE only
    cpu_request    = "500m"  # BE only
    cpu_limit      = "1000m" # BE only
    memory_request = "64Mi"  # BE only
    memory_limit   = "256Mi" # BE only
  }
}
