resource "portainer_gitops_workflow" "apps" {
  name               = "apps"
  engine             = "reconcile"
  reconcile_interval = "5m"

  artifact {
    name                  = "crds"
    deployment_type       = "kubernetes"
    environment_group_ids = [portainer_endpoint_group.production.id]

    file {
      source_id = portainer_gitops_source.platform.id
      path      = "crds"
      ref       = "refs/heads/main"
    }
  }

  artifact {
    name                  = "web"
    deployment_type       = "kubernetes"
    environment_group_ids = [portainer_endpoint_group.production.id]
    dependencies          = ["crds"]

    file {
      source_id = portainer_gitops_source.platform.id
      path      = "charts/web"
      ref       = "refs/heads/main"
    }

    helm {
      chart_path   = "charts/web"
      release_name = "web"
      namespace    = "web"
      values_files = ["charts/web/values-prod.yaml"]

      upgrade {
        retries  = 2
        strategy = "rollback"
      }
    }

    config {
      drift_mode       = "enabled"
      ignore_paths     = ["/spec/replicas"]
      timeout          = "5m"
      kubernetes_prune = true
    }
  }
}
