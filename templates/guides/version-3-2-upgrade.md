---
page_title: "Upgrading to v3.2.0"
subcategory: ""
description: |-
  What changes in v3.2.0 of the Portainer provider: Portainer Business Edition 3.2 support, resource identity and list resources for 28 more types, full coverage of the Portainer API request fields, in-place Git and Helm updates, container recreate, and fixes.
---

# Upgrading to v3.2.0

v3.2.0 is a minor release: configurations, state and import IDs written for v3.1.0 and v3.0.0 keep working. Upgrade the version constraint, run `terraform init -upgrade` and `terraform plan`; the plan should be empty. Every new argument is optional and is sent to Portainer only when it is configured, so older Portainer servers see the requests they saw before.

## Supported Portainer versions

v3.2.0 supports Portainer Business Edition 3.2. Portainer 3.2 adds no API the provider has to change for: its only new endpoint, container recreate, is the new `portainer_docker_container_recreate` resource and action (below), and works on every supported Portainer version.

Every pull request is tested against Portainer Business Edition 2.45.6, 3.0.1, 3.1.0 and 3.2.1, and against Community Edition 2.45.6. A daily run also tests Community Edition 2.39 LTS. Resources and arguments that need a newer Portainer than the server fail with an error that names the requirement.

## Changes in behaviour

- **`portainer_settings` `global_deployment_options`** no longer resets deployment options set in the Portainer UI. v3.1.0 sent only `hide_stacks_functionality` and Portainer, which replaces the whole object, cleared the other options on every apply. v3.2.0 starts from the options Portainer reports and changes only the configured ones.
- **`portainer_stack`**: changing `repository_url` or `helm_chart_path` of a Git stack is now an in-place update that keeps the stack ID instead of a replacement (setting or removing them still replaces). If the server does not apply the change, the apply fails with a message saying to replace the stack (`terraform apply -replace=<address>`). Changing `additional_helm_values_files` now reaches Portainer; v3.1.0 did not send it on update.
- **`portainer_kubernetes_helm`**: the new `version` argument upgrades the release in place when changed (Helm upgrade, same release, next revision). With an exact version, an upgrade or rollback made outside Terraform shows as drift; version constraints such as `~1.2` are not compared. The `timeouts` block has a new `update` timeout (default 15 minutes).
- **`portainer_edge_stack`**: `retry_deploy` is now sent on every create and update. A string edge stack with `retry_deploy = true` no longer fails with "inconsistent result after apply".
- **`portainer_edge_stack` `helm_config.chart_version`**: Portainer 2.45.6 and 3.2 record the exact chart version they deploy when `chart_version` is left out. v3.1 then planned `chart_version` as "(known after apply)" on every plan. v3.2.0 keeps the recorded version, and an update redeploys that version instead of the newest one. To move the stack to another version, set `chart_version`. On older Portainer servers nothing changes. Removing `chart_version` from the configuration also keeps the version the stack runs now.
- **`portainer_edge_stack` from a file** (`stack_file_path`): creating one on Portainer Business Edition 2.45.6 or 3.2 failed with "Invalid stagger option", since those versions need a stagger option in the file upload. Without `stagger_config` the provider now sends Portainer's default (all environments at once).
- **`portainer_settings` `ldap_settings`**: Portainer 3.2 drops the `reader_dn` of an anonymous bind (`anonymous_mode = true`), which does not use it. The configured `reader_dn` stays in state, so such a configuration no longer plans a change on every run.
- **`portainer_deploy` and `portainer_check`** on a Docker Swarm manager now also handle a Compose stack (a standalone stack deployed on that host). v3.1.0 looked only for Swarm stacks and services, so `portainer_deploy` failed with "stack not found in swarm" and `portainer_check` never found the stack's containers.
- **`portainer_kubernetes_crd`** on Portainer Community Edition, which has no CRD API, fails with an error saying it needs Business Edition, instead of a bare "404 page not found".
- **`portainer_kubernetes_manifest_dry_run`** on Portainer older than 2.45 (the 2.39 LTS line) fails with an error saying it needs Portainer 2.45 or later, instead of a bare "404 page not found".
- **`portainer_helm_user_repository`** import IDs are now `<user_id>:<id>`. The bare repository ID is still accepted, but it never worked in practice: the import could not find the repository because the owning user was unknown.
- **Business Edition arguments on Community Edition**: the new Business Edition only arguments (listed below) fail the apply or read on a Community Edition server with an error naming the arguments, instead of being ignored by the server and showing as drift on the next plan.

## Resource identity and list resources

28 more resource types have a resource identity (import with an `identity` block, Terraform 1.12+), most of them also a list resource for `terraform query` (Terraform 1.14+). OpenTofu supports neither yet.

| Identity and list resource | Identity only |
|---|---|
| `portainer_addon`, `portainer_alerting_rule`, `portainer_cloud_credentials`, `portainer_d2k_environment`, `portainer_edge_update_schedules`, `portainer_kubesolo_offline_bundle`, `portainer_policy`, `portainer_team_membership`, `portainer_shared_git_credential`, `portainer_endpoint_group_access`, `portainer_registry_access`, `portainer_helm_user_repository`, `portainer_kubernetes_namespace`, `portainer_kubernetes_helm`, `portainer_kubernetes_ingresses`, `portainer_kubernetes_gateway`, `portainer_kubernetes_gateway_http_route`, `portainer_kubernetes_persistent_volume`, `portainer_kubernetes_scoped_kubeconfig` | `portainer_omni_cluster`, `portainer_addon_access`, `portainer_addon_config`, `portainer_alerting_rule_groups`, `portainer_alerting_rule_tiers`, `portainer_alerting_silence`, `portainer_kubernetes_pod_security_rule`, `portainer_kubernetes_ingresscontrollers`, `portainer_kubernetes_namespace_ingresscontrollers` |

Identity-only types have no Portainer endpoint that lists them, or exist once per environment, namespace or parent object. Each resource page shows its identity attributes; they are the parts of its import ID. Resources created before v3.2.0 get their identity on the first refresh.

`examples/list_resources/portainer.tfquery.hcl` has a `list` block for each of the 54 list resources.

## New arguments

All of them are optional. "BE" marks arguments that need Portainer Business Edition 2.45 or later.

**Stacks and Edge stacks**
- `portainer_edge_stack`: `retry_period` (BE), `prune` and `remove_volumes` (BE, Docker edge stacks), `tlsskip_verify`, and for Helm charts from a Git repository (BE, `deployment_type = 1`) `helm_chart_path`, `additional_helm_values_files`, `helm_namespace`, `helm_atomic`, `helm_timeout`. All except `tlsskip_verify` change in place. Edge stacks need Edge Compute enabled in the Portainer settings.
- `portainer_stack`: `repository_url`, `helm_chart_path` and `additional_helm_values_files` are now also sent on the Git update (see above); `kubernetes_prune` / `kubernetes_force_apply` were already sent.

**Helm and GitOps**
- `portainer_kubernetes_helm`: `version`, `atomic`, `registry_id` (BE, OCI registry; changing it reinstalls the release).
- `portainer_gitops_source` and the `portainer_gitops_source_connection` data source: `authentication_type`, `git_provider`, `shared_credential_id` (BE). With `shared_credential_id`, `username` and `password` can be left out. The API field is called `provider`, which Terraform reserves, hence `git_provider`.
- `portainer_shared_git_credential`: `git_provider` (BE).
- Data sources `portainer_gitops_repo_refs`, `portainer_gitops_repo_file`, `portainer_gitops_repo_file_search`, `portainer_gitops_helm_values`: `source_id` and `stack_id` to use the credentials of a stored source or stack; `portainer_helm_git_dryrun`: `source_id`.

**LDAP and settings**
- LDAP data sources (`portainer_ldap_check`, `portainer_ldap_users`, `portainer_ldap_groups`, `portainer_ldap_admin_groups`, `portainer_ldap_login_test`): `tls`, `tls_ca_cert`, `tls_cert`, `tls_key`, and `urls`, `server_type`, `kerberos` (BE). LDAPS with a private CA works with `tls = true` and the CA uploaded through `portainer_tls` (`certificate = "ca"`, `folder = "ldap"`).
- `portainer_ldap_settings`: `kerberos` block (BE) with `kerberos_password_wo` / `kerberos_password_wo_version` as the write-only alternative to `kerberos.password`. Portainer replaces the whole LDAP settings object, so Kerberos settings made outside Terraform are cleared when the resource applies without a `kerberos` block; this was already the case before.
- `portainer_settings` `global_deployment_options`: `hide_add_with_form`, `hide_file_upload`, `hide_web_editor`, `per_env_override`, `require_note_on_applications`, `min_application_note_length` (BE).

**Registries**
- `portainer_registry`: `gitlab_project_id` and `gitlab_project_path` for GitLab registries. Portainer only takes them on create, so changing them replaces the registry.

## New resource and action

- `portainer_docker_container_recreate` recreates a Docker container with the same configuration, optionally pulling its image first (`pull_image`), like the **Recreate** button in the Portainer UI. Portainer moves the container's access control and webhook to the new container. The resource runs once and again when `triggers` change; the action (Terraform 1.14+) runs on demand or from a lifecycle `action_trigger`. `node_name` targets the node of a Swarm environment managed through the Portainer Agent.

## API fields deliberately not exposed

Since v3.2.0 the provider's CI checks every request field of the Portainer API, nested fields included, against what the provider sends. The few fields left out are owned by another resource or ignored by Portainer:

- GPUs, change window and deployment options of an environment: use `portainer_endpoint_settings`, which already manages them; a second owner on `portainer_environment` would undo its changes.
- TLS of a registry: use `portainer_registry_configure` (`tls`).
- Named service ports on Ingress paths: Portainer ignores them when writing the Ingress.
- Creating a Business Edition environment from a kubeconfig: Portainer derives the address and type from the kubeconfig, which does not fit `portainer_environment`.

## Documentation

Every example in the documentation is now a real file under `examples/` (the tfplugindocs layout, for example `examples/resources/portainer_tag/resource.tf`), formatted with `terraform fmt` and checked in CI. Several examples that were not valid HCL or used the wrong type are fixed, among them `portainer_edge_job`, `portainer_cloud_credentials` (`credentials` is a map, not `jsonencode(...)`), `portainer_docker_volume` (cluster volume blocks) and the resource names in the Kubernetes application, Ingress and service account examples.
