data "portainer_ldap_groups" "teams" {
  url       = "ldap.example.com:389"
  reader_dn = "cn=readonly,dc=example,dc=com"
  password  = var.ldap_password

  group_search {
    group_base_dn   = "ou=groups,dc=example,dc=com"
    group_filter    = "(objectClass=groupOfNames)"
    group_attribute = "member"
  }
}
