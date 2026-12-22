resource "portainer_alerting_settings" "external" {
  enabled       = true
  name          = "External AlertManager"
  url           = "http://alertmanager.monitoring.svc:9093"
  portainer_url = "https://portainer.example.com"
}
