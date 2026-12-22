data "portainer_gitops_source_connection" "check" {
  url           = "https://github.com/acme/infra.git"
  username      = "ci-bot"
  password      = var.git_token
  fail_on_error = true
}

resource "portainer_gitops_source" "infra" {
  depends_on = [data.portainer_gitops_source_connection.check]

  url      = "https://github.com/acme/infra.git"
  username = "ci-bot"
  password = var.git_token
}
