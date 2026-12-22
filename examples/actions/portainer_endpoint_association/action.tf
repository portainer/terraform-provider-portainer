action "portainer_endpoint_association" "edge" {
  config {
    endpoint_id = 12
  }
}

resource "terraform_data" "edge_host" {
  input = var.edge_host_serial

  lifecycle {
    action_trigger {
      events  = [before_update]
      actions = [action.portainer_endpoint_association.edge]
    }
  }
}
