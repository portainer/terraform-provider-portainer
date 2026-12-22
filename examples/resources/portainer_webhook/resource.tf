resource "portainer_webhook" "stack" {
  endpoint_id  = 1
  resource_id  = "3" # Stack ID
  webhook_type = 1   # 1 = Stack
}
