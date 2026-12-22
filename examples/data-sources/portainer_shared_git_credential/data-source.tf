data "portainer_shared_git_credential" "my_cred" {
  name = "my-git-credential"
}

output "credential_id" {
  value = data.portainer_shared_git_credential.my_cred.id
}
