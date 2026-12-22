resource "portainer_edge_configurations" "example_edge_configuration" {
  name           = "Test Edge Config"
  type           = "general"
  category       = "configuration"
  base_dir       = "/etc/some/path/of/edge/config" # optional
  edge_group_ids = [1]                             # optional
  file_path      = "${path.module}/config.zip"
}
