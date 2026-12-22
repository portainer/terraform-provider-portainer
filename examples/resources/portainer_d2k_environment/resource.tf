resource "portainer_d2k_environment" "team_a" {
  parent_environment_id = portainer_environment.k8s_edge.id
  name                  = "team-a"
  environment_name      = "Team A (D2K)"
  swarm_mode            = false
  group_id              = portainer_endpoint_group.teams.id
  tag_ids               = [portainer_tag.d2k.id]
}

resource "portainer_docker_network" "team_a" {
  endpoint_id = portainer_d2k_environment.team_a.environment_id
  name        = "team-a-net"
}
