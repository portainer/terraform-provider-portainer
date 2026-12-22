data "portainer_webhook" "stack_webhook" {
  resource_id = "12" # ID of the stack or service
  endpoint_id = 1    # ID of the environment
}

output "webhook_url" {
  value = "https://portainer.example.com/api/webhooks/${data.portainer_webhook.stack_webhook.token}"
}
