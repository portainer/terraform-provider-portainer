resource "portainer_policy" "docker_security" {
  name               = "Docker Security Baseline"
  environment_type   = "docker"
  policy_type        = "security-docker"
  environment_groups = [3]
  allow_override     = true

  data = jsonencode({
    disablePrivilegedMode = true
  })
}
