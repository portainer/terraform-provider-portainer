resource "portainer_registry" "quay" {
  name                   = "Quay"
  url                    = "quay.io"
  type                   = 1
  authentication         = true
  username               = "quay-user"
  password               = "quay-token"
  quay_use_organisation  = true    # optional
  quay_organisation_name = "myorg" # optional, but if define/exist quay_use_organisation you must define also value fot this variable
}
