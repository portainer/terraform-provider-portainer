resource "portainer_environment" "your-host" {
  name                = "Your Host"
  environment_address = "tcp://192.168.1.100:2375"
  public_ip           = "public.example.com"
  type                = 1
  group_id            = 1
}
