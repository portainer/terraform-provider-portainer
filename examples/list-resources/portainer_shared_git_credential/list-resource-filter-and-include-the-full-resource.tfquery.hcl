list "portainer_shared_git_credential" "selected" {
  provider         = portainer
  include_resource = true

  config {
    name = "github"
  }
}
