resource "portainer_stack_delete_by_name" "legacy" {
  name        = "legacy-app"
  namespace   = "legacy-apps"
  endpoint_id = 4
  external    = true
}
