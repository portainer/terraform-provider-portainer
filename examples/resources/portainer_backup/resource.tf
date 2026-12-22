resource "portainer_backup" "backup" {
  password    = "your-backup-password"
  output_path = "backup.tar.gz"
}
