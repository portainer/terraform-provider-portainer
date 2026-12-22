resource "portainer_user_git_credential" "token_example" {
  user_id            = 1
  name               = "my-git-token"
  username           = "git-user"
  password           = "ghp_xxxxxxxxxxxxxxxxxxxx"
  authorization_type = 1
}
