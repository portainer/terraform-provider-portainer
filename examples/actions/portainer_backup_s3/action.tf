action "portainer_backup_s3" "nightly" {
  config {
    access_key_id      = var.s3_access_key_id
    secret_access_key  = var.s3_secret_access_key
    bucket_name        = "portainer-backups"
    region             = "eu-central-1"
    s3_compatible_host = "https://s3.eu-central-1.amazonaws.com"
    password           = var.backup_password
  }
}

resource "terraform_data" "release" {
  input = var.release

  lifecycle {
    action_trigger {
      events  = [before_update]
      actions = [action.portainer_backup_s3.nightly]
    }
  }
}
