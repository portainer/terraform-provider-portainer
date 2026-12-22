resource "portainer_sshkeygen" "generated" {}

output "public_key" {
  value = portainer_sshkeygen.generated.public
}
