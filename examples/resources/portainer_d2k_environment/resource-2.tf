resource "portainer_d2k_environment" "teams" {
  for_each              = toset(["team-a", "team-b"])
  parent_environment_id = var.kubernetes_environment_id
  name                  = each.key
}
