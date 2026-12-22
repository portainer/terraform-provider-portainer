data "portainer_kubernetes_persistent_volume_claims" "pending" {
  endpoint_id = portainer_environment.prod.id
}

output "unbound_claims" {
  value = [
    for c in data.portainer_kubernetes_persistent_volume_claims.pending.claims : "${c.namespace}/${c.name}"
    if c.phase != "Bound"
  ]
}
