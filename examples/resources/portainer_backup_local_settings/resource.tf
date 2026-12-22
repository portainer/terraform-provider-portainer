resource "portainer_backup_local_settings" "nightly" {
  cron_rule      = "0 3 * * *"
  retention_days = 14

  # Required in FIPS mode (Portainer BE 3.1+); keeps it out of state:
  # password_wo         = var.backup_archive_password
  # password_wo_version = 1
}
