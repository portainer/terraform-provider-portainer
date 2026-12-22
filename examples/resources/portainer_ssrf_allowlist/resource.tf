resource "portainer_ssrf_allowlist" "main" {
  mode    = "audit"
  entries = ["https://hooks.example.com"]
}
