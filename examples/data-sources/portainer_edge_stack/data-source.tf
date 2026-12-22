data "portainer_edge_stack" "monitoring" {
  name = "edge-monitoring"
}

output "edge_stack_id" {
  value = data.portainer_edge_stack.monitoring.id
}
