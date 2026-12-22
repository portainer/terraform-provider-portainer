data "portainer_kubernetes_manifest_dry_run" "gate" {
  environment_id  = 1
  manifests       = [file("deployment.yaml")]
  fail_on_invalid = true
}
