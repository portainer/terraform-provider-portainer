resource "portainer_deploy" "standalone_deploy" {
  endpoint_id     = 1
  stack_name      = "nginx"
  stack_env_var   = "VERSION"
  services_list   = "web"
  revision        = "1.29"
  update_revision = true
  force_update    = false
  wait            = 10
}
