data "portainer_gitops_sources" "all" {
  search = "acme"
  order  = "asc"
  sort   = "name"
}

output "broken_sources" {
  value = [
    for s in data.portainer_gitops_sources.all.sources : "${s.name}: ${s.status_error}"
    if s.status == "error"
  ]
}

output "sources_needing_attention" {
  value = data.portainer_gitops_sources.all.summary[0].error
}
