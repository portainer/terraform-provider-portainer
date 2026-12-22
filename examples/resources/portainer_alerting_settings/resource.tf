resource "portainer_alerting_settings" "main" {
  enabled       = true
  name          = "Internal AlertManager"
  portainer_url = "https://portainer.example.com"

  notification_channels {
    channel_id = 1
    name       = "ops-slack"
    type       = "slack"
    enabled    = true

    config = {
      webhookURL = "https://hooks.slack.com/services/T00/B00/xxx"
      channel    = "#alerts"
    }
  }
}
