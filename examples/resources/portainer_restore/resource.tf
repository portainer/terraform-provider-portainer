resource "portainer_restore" "bootstrap" {
  file_content_base64    = filebase64("portainer-backup.tar.gz")
  file_name              = "portainer-backup.tar.gz"
  password               = var.backup_password
  setup_token_wo         = var.setup_token
  setup_token_wo_version = 1
}
