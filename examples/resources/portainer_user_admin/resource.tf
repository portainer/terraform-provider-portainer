resource "portainer_user_admin" "init_admin_user" {
  username    = "admin"
  password    = var.portainer_admin_password
  setup_token = var.portainer_setup_token # Portainer 2.45+
}
