resource "portainer_chat" "test" {
  context        = "environment_aware"
  environment_id = 1
  message        = "Your text/message"
  model          = "gpt-3.5-turbo"
}

output "chat_message" {
  value = portainer_chat.test.response_message
}

output "chat_yaml" {
  value = portainer_chat.test.response_yaml
}
