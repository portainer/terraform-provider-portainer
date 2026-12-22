resource "portainer_backup_s3_restore" "recover" {
  bucket_name       = "acme-backups"
  filename          = "portainer-2026-09-15.tar.gz"
  region            = "eu-central-1"
  access_key_id     = var.aws_access_key_id
  secret_access_key = var.aws_secret_access_key
  password          = var.backup_archive_password
}
