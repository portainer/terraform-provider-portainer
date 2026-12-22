resource "portainer_shared_git_credential" "token_example" {
  name               = "my-git-token"
  username           = "git-user"
  password           = "ghp_xxxxxxxxxxxxxxxxxxxx"
  authorization_type = 1
}
