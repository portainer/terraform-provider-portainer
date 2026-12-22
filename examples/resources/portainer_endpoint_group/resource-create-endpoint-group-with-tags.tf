resource "portainer_tag" "your-tag" {
  name = "your-tag"
}

resource "portainer_endpoint_group" "your-group" {
  name        = "Your group"
  description = "Group for something"
  tag_ids     = [portainer_tag.your-group.id]
}
