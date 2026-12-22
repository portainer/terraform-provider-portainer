resource "portainer_settings" "example" {
  authentication_method = 1
  logo_url              = "https://www.portainer.io/hubfs/portainer-logo-black.svg"
  snapshot_interval     = "15m"
  user_session_timeout  = "8h"

  internal_auth_settings {
    required_password_length = 18
  }

  ldap_settings {
    anonymous_mode    = true
    auto_create_users = true
    password          = "readonly"
    reader_dn         = "cn=readonly-account,dc=example,dc=com"
    start_tls         = true
    url               = "ldap.example.com:389"
  }
}
