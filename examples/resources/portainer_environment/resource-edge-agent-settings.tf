resource "portainer_environment" "edge_async" {
  name                       = "Edge Device (async)"
  environment_address        = "https://portainer.example.com:9443"
  type                       = 4
  edge_tunnel_server_address = "tunnel.example.com:8000"
  edge_checkin_interval      = 10

  # Business Edition only
  edge_async_mode        = true
  edge_ping_interval     = 60
  edge_snapshot_interval = 300
  edge_command_interval  = 60
}
