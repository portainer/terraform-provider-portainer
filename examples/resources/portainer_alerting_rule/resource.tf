resource "portainer_alerting_rule" "disk_almost_full" {
  name                        = "Disk almost full"
  description                 = "Root filesystem above 90% for 10 minutes."
  category                    = "environment"
  enabled                     = true
  severity                    = "warning"
  metric_type                 = "percentage"
  promql_expr                 = "100 - (node_filesystem_avail_bytes{mountpoint=\"/\"} / node_filesystem_size_bytes{mountpoint=\"/\"} * 100)"
  condition_operator          = ">"
  threshold                   = 90
  for_duration_minutes        = 10
  supported_environment_types = "kubernetes"
  endpoint_group_ids          = [2]

  labels = {
    team = "platform"
  }
}
