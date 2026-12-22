resource "portainer_user" "your-user" {
  username  = "youruser"
  role      = 2
  ldap_user = true
}
