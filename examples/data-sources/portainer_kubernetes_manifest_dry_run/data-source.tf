data "portainer_kubernetes_manifest_dry_run" "app" {
  environment_id = 1
  namespace      = "default"

  manifests = [
    file("configmap.yaml"),
    file("service.yaml"),
  ]
}

output "dry_run_failures" {
  value = [
    for r in data.portainer_kubernetes_manifest_dry_run.app.results : "${r.kind}/${r.name}: ${r.message}"
    if r.status != "pass"
  ]
}
