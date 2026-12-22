data "portainer_edge_stack_stagger_status" "monitoring" {
  edge_stack_id = portainer_edge_stack.monitoring.id
}
