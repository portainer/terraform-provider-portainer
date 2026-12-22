resource "portainer_tag" "your-tag" {
  name = "your-tag"
}

resource "portainer_environment" "your-host" {
  name                = "Your Host"
  environment_address = "tcp://192.168.1.101:9001"
  public_ip           = "public.example.com"
  type                = 2
  group_id            = 1
  tag_ids             = [portainer_tag.your-group.id]

  user_access_policies = {
    "3" = 1 # userID 3 -> roleID 1
  }

  team_access_policies = {
    "2" = 2 # teamID 2 -> roleID 2
  }
}
