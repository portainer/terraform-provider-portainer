resource "portainer_gitops_workflow" "platform" {
  name       = "platform"
  on_destroy = "destroy"

  artifact {
    name            = "monitoring"
    type            = "edgeStack"
    deployment_type = "compose"
    edge_group_ids  = [portainer_edge_group.shops.id]

    file {
      source_id = portainer_gitops_source.platform.id
      path      = "monitoring/portainer.yaml"
      ref       = "refs/heads/main"
    }

    config {
      pre_pull_image = true
      registry_ids   = [portainer_registry.internal.id]

      environment = {
        LOG_LEVEL = "info"
      }

      parallel {
        batch_count    = 5
        delay          = "30"
        failure_action = "continue"
      }
    }
  }
}
