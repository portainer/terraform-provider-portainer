resource "portainer_ldap_settings" "ldap" {
  url       = "ldap://ldap.example.com:389"
  reader_dn = "cn=readonly,dc=example,dc=com"
  password  = "ldap-readonly-password"

  search_settings {
    base_dn             = "dc=example,dc=com"
    filter              = "(objectClass=person)"
    user_name_attribute = "uid"
  }

  group_search_settings {
    group_base_dn   = "ou=groups,dc=example,dc=com"
    group_filter    = "(objectClass=groupOfNames)"
    group_attribute = "member"
  }

  tls_config {
    tls             = true
    tls_skip_verify = false
  }
}
