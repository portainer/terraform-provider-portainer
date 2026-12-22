resource "portainer_check" "standalone_check" {
  endpoint_id         = 1
  stack_name          = "nginx"
  services_list       = "web"
  revision            = "1.29"
  desired_state       = "running"
  wait                = 10
  max_retries         = 3
  wait_between_checks = 5
}
