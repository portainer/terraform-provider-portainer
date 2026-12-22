# List resources and import by identity

Finds existing Portainer objects with `terraform query` and imports them by
resource identity.

- `portainer.tfquery.hcl` has a `list` block for every list resource of the
  provider: tags, environments, users, teams, team memberships, environment
  groups and their access, Edge groups, stacks, jobs, configurations and
  update schedules, registries and their access, custom templates, webhooks,
  GitOps sources and workflows, shared git credentials, cloud credentials,
  add-ons, alert rules, policies, OIDC clients, D2K environments and KubeSolo
  offline bundles.
- Docker networks, volumes, secrets, configs, nodes and plugins and the
  stacks are listed for one environment (`docker_endpoint_id`), the Helm
  repositories for one user (`user_id`).
- Kubernetes objects (applications, cron jobs, jobs, service accounts,
  ConfigMaps, secrets, services, roles and bindings, storage classes,
  volumes, namespaces, Helm releases, Ingresses, PersistentVolumes, Gateway
  API Gateways and HTTPRoutes, scoped kubeconfigs) are listed for one
  Kubernetes environment (`kubernetes_endpoint_id`).
- `main.tf` has a commented `import` block that imports a tag by identity.

## Requirements

- Terraform 1.14 or later for `terraform query` and list resources; import by
  identity alone needs Terraform 1.12. OpenTofu supports neither.
- terraform-provider-portainer 3.1.0 or later.

## Usage

```shell
terraform init
terraform query -var portainer_url=https://portainer.example.com -var portainer_api_key=...

# Write resource and import blocks for every result, then review and apply them:
terraform query -generate-config-out=generated.tf
terraform plan
```

The list resources are documented in [docs/list-resources](../../docs/list-resources/).
