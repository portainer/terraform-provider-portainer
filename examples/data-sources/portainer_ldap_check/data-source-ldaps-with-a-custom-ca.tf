resource "portainer_tls" "ldap_ca" {
  certificate = "ca"
  folder      = "ldap"
  file_path   = "${path.module}/ldap-ca.pem"
}

data "portainer_ldap_check" "ldaps" {
  depends_on = [portainer_tls.ldap_ca]
  url        = "ldaps.example.com:636"
  tls        = true
  reader_dn  = "cn=reader,dc=example,dc=com"
  password   = var.ldap_password
}
