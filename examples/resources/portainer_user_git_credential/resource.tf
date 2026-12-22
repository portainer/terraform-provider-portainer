resource "portainer_user_git_credential" "example" {
  user_id            = 1
  name               = "my-git-credential"
  username           = "git-user"
  password           = "git-password"
  authorization_type = 0
}
