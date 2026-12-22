data "portainer_ldap_check" "corp" {
  url       = "ldap.example.com:389"
  reader_dn = "cn=reader,dc=example,dc=com"
  password  = var.ldap_password
  start_tls = true
}

resource "portainer_ldap_settings" "corp" {
  depends_on = [data.portainer_ldap_check.corp]
  # ...
}
