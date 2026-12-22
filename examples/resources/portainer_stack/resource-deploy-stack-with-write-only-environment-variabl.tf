ephemeral "vault_kv_secret_v2" "db" {
  mount = "secret"
  name  = "app/db"
}

resource "portainer_stack" "app" {
  name               = "app"
  deployment_type    = "standalone"
  method             = "string"
  endpoint_id        = 1
  stack_file_content = file("docker-compose.yml")

  env {
    name  = "TZ"
    value = "Europe/Prague"
  }

  env_wo {
    name  = "DB_PASSWORD"
    value = ephemeral.vault_kv_secret_v2.db.data["password"]
  }

  # Write-only values cannot be compared: bump this to redeploy with new values.
  env_wo_version = 1
}
