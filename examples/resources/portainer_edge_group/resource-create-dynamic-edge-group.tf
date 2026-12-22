resource "portainer_tag" "your-tag" {
  name = "your-tag"
}

resource "portainer_edge_group" "dynamic_group" {
  name          = "dynamic-group"
  dynamic       = true
  partial_match = true
  tag_ids       = [portainer_tag.your-group.id]
}
