action "portainer_container_exec" "migrate" {
  config {
    endpoint_id  = 1
    service_name = "app"
    command      = "php artisan migrate --force"
  }
}

resource "portainer_stack" "app" {
  # ...

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.portainer_container_exec.migrate]
    }
  }
}
