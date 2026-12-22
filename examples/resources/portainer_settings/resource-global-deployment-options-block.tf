resource "portainer_settings" "this" {
  global_deployment_options {
    hide_web_editor              = true
    require_note_on_applications = true
    min_application_note_length  = 10
  }
}
