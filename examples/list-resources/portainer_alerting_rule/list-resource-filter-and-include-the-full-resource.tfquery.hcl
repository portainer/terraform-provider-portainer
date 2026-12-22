list "portainer_alerting_rule" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name     = "High CPU"
    category = "environment"
  }
}
