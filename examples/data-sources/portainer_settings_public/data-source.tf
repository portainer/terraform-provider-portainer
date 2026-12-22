data "portainer_settings_public" "this" {}

# Edge environments and Edge stacks need the feature switched on.
resource "portainer_environment" "edge" {
  count = data.portainer_settings_public.this.enable_edge_compute_features ? 1 : 0

  name                = "edge-device"
  environment_address = "https://portainer.example.com"
  type                = 4
}
