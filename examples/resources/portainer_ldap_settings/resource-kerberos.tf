resource "portainer_ldap_settings" "ad" {
  urls                = ["ldaps://dc1.example.com:636"]
  server_type         = 2
  reader_dn           = "cn=reader,dc=example,dc=com"
  password_wo         = var.ldap_password
  password_wo_version = 1

  kerberos {
    realm         = "EXAMPLE.COM"
    service       = "ldap"
    username      = "portainer"
    configuration = file("krb5.conf")
  }
  kerberos_password_wo         = var.kerberos_password
  kerberos_password_wo_version = 1
}
