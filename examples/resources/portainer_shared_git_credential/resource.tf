resource "portainer_shared_git_credential" "example" {
  name               = "my-git-credential"
  username           = "git-user"
  password           = "git-password"
  authorization_type = 0
  url_pattern        = "github.com/my-org/*" # required by Business Edition 3.1 and later
}
