resource "portainer_webhook" "deploy" {
  endpoint_id        = portainer_environment.prod.id
  resource_id        = portainer_stack.web.id
  webhook_type       = 1
  reassign_on_change = true
}
