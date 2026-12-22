### Pull image for new version of the service
resource "portainer_docker_image" "pull" {
  endpoint_id = 1
  image       = "nginx:1.29"
}

### Deploy new version of the service
resource "portainer_deploy" "deploy" {
  depends_on = [portainer_docker_image.pull]

  endpoint_id     = 1
  stack_name      = "nginx"
  services_list   = "web"
  revision        = "1.29"
  update_revision = true
  stack_env_var   = "VERSION"
  force_update    = true
  wait            = 10
}

### Execute command inside the updated container/service
resource "portainer_container_exec" "exec" {
  depends_on = [portainer_deploy.deploy]

  endpoint_id  = 1
  service_name = "web"
  command      = "nginx -s reload"
  user         = "root"
}

### Check service or container status after deployment
resource "portainer_check" "check" {
  depends_on = [portainer_container_exec.exec]

  endpoint_id         = 1
  stack_name          = "nginx"
  services_list       = "web"
  revision            = "1.29"
  desired_state       = "running"
  max_retries         = 3
  wait                = 10
  wait_between_checks = 5
}

### Optional — Output results from each step
output "deploy_log" {
  value = portainer_deploy.deploy.output
}

output "exec_output" {
  value = portainer_container_exec.exec.output
}

output "check_result" {
  value = portainer_check.check.output
}
