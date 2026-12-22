data "portainer_policy_observability_test" "oneuptime" {
  one_uptime_url = "https://oneuptime.example.com"
  api_key        = var.oneuptime_api_key
  project_id     = var.oneuptime_project
}
