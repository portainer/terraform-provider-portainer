data "portainer_tag" "production" {
  name = "production"
}

resource "portainer_environment" "prod" {
  name                = "Production Env"
  environment_address = "tcp://example.com:2375"
  type                = 1
  tag_ids             = [data.portainer_tag.production.id]
}
