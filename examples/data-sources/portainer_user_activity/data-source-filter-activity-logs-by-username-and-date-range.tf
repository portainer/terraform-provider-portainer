data "portainer_user_activity" "filtered" {
  log_type  = "activity"
  username  = ["admin"]
  after     = 1700000000
  before    = 1710000000
  sort_by   = "timestamp"
  sort_desc = true
}
