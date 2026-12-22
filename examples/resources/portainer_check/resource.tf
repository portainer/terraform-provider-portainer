resource "portainer_check" "swarm_check" {
  endpoint_id         = 1
  stack_name          = "my-swarm-stack"
  services_list       = "web,api"
  revision            = "1.29"
  desired_state       = "running"
  max_retries         = 3
  wait                = 10
  wait_between_checks = 5
}
