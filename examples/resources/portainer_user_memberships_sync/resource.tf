resource "portainer_user_memberships_sync" "example" {
  user_id = portainer_user.alice.id

  triggers = {
    run_at = timestamp()
  }
}
