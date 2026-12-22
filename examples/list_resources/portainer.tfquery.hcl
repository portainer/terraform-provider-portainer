# Run with `terraform query` (Terraform 1.14+). OpenTofu does not support
# list resources.

# Every tag, with the full resource state.
list "portainer_tag" "all" {
  provider         = portainer
  include_resource = true
}

# The environments of one environment group.
list "portainer_environment" "group" {
  provider = portainer

  config {
    group_id = var.environment_group_id
  }
}

# Administrators only.
list "portainer_user" "admins" {
  provider = portainer

  config {
    role = 1
  }
}

# Every other list resource of the provider, unfiltered.
list "portainer_team" "all" {
  provider = portainer
}

list "portainer_endpoint_group" "all" {
  provider = portainer
}

list "portainer_edge_group" "all" {
  provider = portainer
}

list "portainer_registry" "all" {
  provider = portainer
}

list "portainer_custom_template" "all" {
  provider = portainer
}

# On Business Edition set endpoint_id and resource_id.
list "portainer_webhook" "all" {
  provider = portainer
}

# Docker objects of one environment (endpoint_id is required).
list "portainer_docker_network" "all" {
  provider = portainer

  config {
    endpoint_id = var.docker_endpoint_id
  }
}

list "portainer_docker_volume" "all" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = var.docker_endpoint_id
  }
}

# Swarm only: secrets, configs and nodes. portainer_docker_plugin works the
# same way on a standalone Docker host.
list "portainer_docker_secret" "all" {
  provider = portainer

  config {
    endpoint_id = var.docker_endpoint_id
  }
}

# Docker standalone, Swarm and Kubernetes stacks; method is inferred
# ("repository" for Git stacks, otherwise "string").
list "portainer_stack" "docker" {
  provider = portainer

  config {
    endpoint_id = var.docker_endpoint_id
  }
}

# Kubernetes objects of one environment (endpoint_id is required). With
# include_resource, manifest holds the live object, so
# `terraform query -generate-config-out` writes a usable configuration.
list "portainer_kubernetes_application" "default" {
  provider         = portainer
  include_resource = true

  config {
    endpoint_id = var.kubernetes_endpoint_id
    namespace   = "default"
  }
}

list "portainer_kubernetes_configmaps" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_clusterrole" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

# Edge stacks and jobs; Edge configurations and GitOps sources and
# workflows need Business Edition.
list "portainer_edge_stack" "all" {
  provider = portainer
}

list "portainer_edge_job" "all" {
  provider = portainer
}

# Swarm configs and nodes and the Docker plugins of one environment.
list "portainer_docker_config" "all" {
  provider = portainer

  config {
    endpoint_id = var.docker_endpoint_id
  }
}

list "portainer_docker_node" "all" {
  provider = portainer

  config {
    endpoint_id = var.docker_endpoint_id
  }
}

list "portainer_docker_plugin" "all" {
  provider = portainer

  config {
    endpoint_id = var.docker_endpoint_id
  }
}

# The remaining Kubernetes manifest resources (endpoint_id is required;
# namespace, where supported, narrows the list to one namespace).
list "portainer_kubernetes_cronjob" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_job" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_serviceaccounts" "default" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
    namespace   = "default"
  }
}

list "portainer_kubernetes_secret" "default" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
    namespace   = "default"
  }
}

list "portainer_kubernetes_service" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_role" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_rolebinding" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_clusterrolebinding" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_storage" "all" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
  }
}

# type: persistent-volume-claim, persistent-volume or volume-attachment.
list "portainer_kubernetes_volume" "claims" {
  provider = portainer

  config {
    endpoint_id = var.kubernetes_endpoint_id
    type        = "persistent-volume-claim"
  }
}

# Kubernetes objects that are not defined by a manifest; these take
# environment_id instead of endpoint_id.
list "portainer_kubernetes_namespace" "all" {
  provider         = portainer
  include_resource = true

  config {
    environment_id = var.kubernetes_endpoint_id
    include_system = false
  }
}

list "portainer_kubernetes_helm" "all" {
  provider = portainer

  config {
    environment_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_ingresses" "all" {
  provider = portainer

  config {
    environment_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_persistent_volume" "all" {
  provider = portainer

  config {
    environment_id = var.kubernetes_endpoint_id
  }
}

# Gateway API objects (Business Edition 3.0+).
list "portainer_kubernetes_gateway" "all" {
  provider = portainer

  config {
    environment_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubernetes_gateway_http_route" "all" {
  provider = portainer

  config {
    environment_id = var.kubernetes_endpoint_id
  }
}

# Active scoped kubeconfigs (Business Edition).
list "portainer_kubernetes_scoped_kubeconfig" "all" {
  provider = portainer

  config {
    environment_id = var.kubernetes_endpoint_id
  }
}

# Edge configurations, Edge update schedules, GitOps sources and workflows
# (Edge configurations and GitOps need Business Edition).
list "portainer_edge_configurations" "all" {
  provider = portainer
}

list "portainer_edge_update_schedules" "all" {
  provider = portainer
}

list "portainer_gitops_source" "all" {
  provider = portainer
}

list "portainer_gitops_workflow" "all" {
  provider = portainer
}

# Access entries and memberships.
list "portainer_team_membership" "all" {
  provider = portainer
}

list "portainer_endpoint_group_access" "group" {
  provider = portainer

  config {
    endpoint_group_id = var.environment_group_id
  }
}

list "portainer_registry_access" "docker" {
  provider = portainer

  config {
    endpoint_id = var.docker_endpoint_id
  }
}

# The Helm repositories of one user (user_id is required).
list "portainer_helm_user_repository" "user" {
  provider = portainer

  config {
    user_id = var.user_id
  }
}

# Credentials; secret values are never part of the results.
list "portainer_shared_git_credential" "all" {
  provider = portainer
}

list "portainer_cloud_credentials" "all" {
  provider = portainer
}

# Add-ons, alert rules, policies and OIDC clients.
list "portainer_addon" "all" {
  provider = portainer
}

list "portainer_alerting_rule" "all" {
  provider = portainer
}

list "portainer_policy" "all" {
  provider = portainer
}

list "portainer_oidc_client" "all" {
  provider = portainer
}

# D2K (Docker on Kubernetes) environments and KubeSolo offline bundles.
list "portainer_d2k_environment" "all" {
  provider = portainer

  config {
    parent_environment_id = var.kubernetes_endpoint_id
  }
}

list "portainer_kubesolo_offline_bundle" "all" {
  provider = portainer
}
