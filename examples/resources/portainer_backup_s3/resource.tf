resource "portainer_backup_s3" "s3_backup" {
  access_key_id      = "s3_access_key"
  secret_access_key  = "s3_secret_key"
  bucket_name        = "s3_bucket"
  region             = "s3_region"
  s3_compatible_host = "s3_endpoint"
  password           = "backup_password"
  cron_rule          = var.backup_cron_rule # optional
}
