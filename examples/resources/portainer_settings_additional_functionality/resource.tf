resource "portainer_settings_additional_functionality" "main" {
  policies = true
}

resource "portainer_policy" "baseline" {
  depends_on = [portainer_settings_additional_functionality.main]
  # ...
}
