# e2e-tests → Go acceptance tests (v3.2.0)

The bash + HCL suites that lived in `e2e-tests/<dir>/` are now Go acceptance tests (`TestAcc*`, `TF_ACC=1`) in
`internal/acc_<area>_test.go`. Only the setup scripts remain in `lib/`: `acc-env.sh` (names the environments, creates the
k3d agent environment, a Swarm service, a container, a fresh Portainer), `be-setup.sh`, `be-k8s-setup.sh`.

Tiers: **CE** = local Docker environment (`PORTAINER_ACC_DOCKER_ENV_ID`), **Swarm** = `PORTAINER_ACC_SWARM_ENV_ID`,
**K8s** = k3d (`PORTAINER_ACC_K8S_ENV_ID`), **Edge** = Edge compute on, no agent needed, **BE** = `PORTAINER_ACC_BE=1`,
**BE 3.0** = BE + `accRequireVersion("3.0.0")` + k3d Edge agent. "Before" = a TestAcc that existed before the migration.

| Former dir | Applied / checked | Tier | Go test |
|---|---|---|---|
| auth | portainer_auth login, jwt set | CE | TestAccAuth_login |
| backup | encrypted backup to a file | CE | TestAccBackup_file |
| be_alerting | adopt + custom rule, update keeps template, destroy deletes custom only | BE | TestAccAlertingRule_adoptAndCustom |
| be_cloud_credentials | create, rename converges | BE | TestAccCloudCredentials_rename |
| be_container_webhook | container webhook (type 2) | BE | TestAccWebhook_beContainer |
| be_d2k | D2K env + volume, import by env ID | BE 3.0 | TestAccD2KEnvironment_volumeImport (+ before: TestAccD2KEnvironmentResource) |
| be_data_sources_30 | 3.0 read-only data sources | BE 3.0 | TestAccBE30DataSources |
| be_endpoint_settings | change window, deployment options | BE | TestAccEndpointSettings_beChangeWindow |
| be_gateway | gateway + HTTP route, listener update in place | BE 3.0 | TestAccKubernetesGateway_listenerUpdate |
| be_gitops | edge group + source + Edge stack workflow | BE | TestAccGitopsWorkflow_edgeStack |
| be_kubernetes_30 | k8s Git stack prune + webhook, quota ceiling, last auth method | BE 3.0 | TestAccKubernetes30_pruneQuotaAuth |
| be_license | key_wo not in state | BE | TestAccLicenses_writeOnly (own workflow step) |
| be_reconcile | reconcile engine workflow + forced reconcile | BE 3.0 | TestAccGitopsWorkflow_reconcileEngine |
| be_scoped_kubeconfig | kubeconfig issued | BE + K8s | TestAccKubernetesScopedKubeconfig_issue |
| be_settings_kube | disable_kube_* switches | BE | TestAccSettings_beKubernetesSwitches |
| container_exec | exec in a stack container, output | CE | TestAccStack_standaloneStringExec |
| custom_template_file | template + file data source round trip | CE | TestAccCustomTemplate_fileRoundTrip |
| custom_template_repository | template from Git | CE | TestAccCustomTemplate_repository |
| custom_template_source | template from a Source (2.43+), API GitConfig, update converges | CE | TestAccCustomTemplate_fromSource |
| custom_template_string | inline template | CE | TestAccCustomTemplate_string |
| data_connection_checks | registry / LDAP checks report failure | CE | TestAccInstanceReadOnlyDataSources |
| data_docker_readonly | dashboard (containers > 0), images | CE | TestAccDockerReadOnlyDataSources |
| data_endpoint_registries | registries, rate limit 0 | CE | TestAccDockerReadOnlyDataSources |
| data_kubernetes_cluster_readonly | cluster, nodes, events, PVs, kubeconfig, describe | K8s | TestAccKubernetesReadOnlyDataSources |
| data_kubernetes_crd | CRD list (was in no workflow) | K8s | TestAccKubernetesReadOnlyDataSources |
| data_kubernetes_workloads | ingress classes, quotas, pods > 0, deployments, replicasets | K8s | TestAccKubernetesReadOnlyDataSources |
| data_portainer_readonly | system, public settings, motd, summary, user access (2.45; skipped on 2.39) | CE | TestAccInstanceReadOnlyDataSources |
| data_role | role lookup (was in no workflow) | CE | before: TestAccUserTeamDataSources |
| data_team_memberships | team leader by role | CE | TestAccUserTeamMembership_lookup |
| data_templates_catalogue | app templates, Helm repo index | CE | TestAccInstanceReadOnlyDataSources |
| deployment | stack → pull → portainer_deploy → exec → check (never converges) | CE | TestAccStack_deploymentFlow |
| docker_config | config with labels, templating | Swarm | TestAccDockerConfig_labelsTemplating |
| docker_image | image pull | CE | before: TestAccDockerObjects_UpgradeFromSDKv2 |
| docker_network | network options + data source | CE | TestAccDockerNetwork_options (+ before: TestAccDockerNetworkResource) |
| docker_plugin | rclone plugin | CE | TestAccDockerPlugin_rclone |
| docker_secret | secret + team resource control | Swarm | TestAccDockerSecret_resourceControl |
| docker_volume | tmpfs volume options, labels | CE | TestAccDockerVolume_options |
| edge_agent_environment | edge env with tag, edge_id set, address and edge_id survive refresh | Edge | TestAccEnvironment_edgeAgentRefresh |
| edge_file / edge_repository / edge_string | static edge group + edge stack | Edge | TestAccEdgeStack_file / _repository / _string |
| endpoint_group | group | CE | before: TestAccEndpointGroupResource_basic |
| endpoint_group_access | team access to a group (was in no workflow) | BE | before: TestAccEndpointGroupAccessResource_basic |
| endpoint_group_membership | joins group, back to Unassigned on destroy | CE | TestAccEndpointGroupMembership_cycle |
| endpoint_relations | tag via bulk relations | CE | TestAccEndpointRelations_tag |
| endpoint_service_update | force service update | Swarm | before: TestAccEndpointServiceUpdateResource |
| endpoint_settings | security switches, GPU | CE | TestAccEndpointSettings_security |
| endpoint_settings_drift_import | API drift in plan, apply restores, import | CE | TestAccEndpointSettings_driftImport |
| endpoint_snapshot | snapshot all | CE | before: TestAccEndpointSnapshotResource |
| endpoint_swarm_stack / stack_swarm_string | Swarm stack from a string | Swarm | TestAccStack_swarmString |
| environment | k3d agent environment (setup of the K8s tier) | K8s | acc-env.sh `ACC_K8S=1` + TestAccEnvironment_kubernetesAgent |
| environment_tags | Docker env with two tags | CE | TestAccEnvironment_dockerTags |
| kubernetes_application / clusterrole / clusterrolebinding / cronjob / job / role / rolebinding / secret / service / serviceaccounts / storage | manifest resource full cycle, object gone after destroy | K8s | TestAccKubernetes{Application_deployment,ClusterRole_manifest,ClusterRoleBinding_manifest,CronJob_manifest,Job_manifest,Role_manifest,RoleBinding_manifest,Secret_manifest,Service_manifest,ServiceAccount_manifest,Storage_manifest} |
| kubernetes_configmaps | ConfigMap manifest | K8s | before: TestAccKubernetesConfigMap_Lifecycle |
| kubernetes_delete_object | delete a role | K8s | TestAccKubernetesDeleteObject_role |
| kubernetes_deployment_scale | scale to 2 (2.45; skipped on 2.39) | K8s | TestAccKubernetesDeploymentScale_cycle |
| kubernetes_environment_config | stored, flags kept, UI drift, import | K8s | TestAccKubernetesEnvironmentConfig_driftImport |
| kubernetes_helm | bitnami nginx release | K8s | TestAccKubernetesHelm_release |
| kubernetes_ingress | ingress | K8s | TestAccKubernetesIngress_basic |
| kubernetes_ingresscontrollers / kubernetes_namespace_ingresscontrollers | traefik | K8s | TestAccKubernetesIngressControllers_traefik |
| kubernetes_manifest_drift | content drift, no false drift, in-place update (UID), replicas kept | K8s | TestAccKubernetesManifest_drift |
| kubernetes_manifest_dry_run | valid passes, invalid fails | K8s | TestAccKubernetesManifestDryRun |
| kubernetes_namespace / kubernetes_namespace_system | namespace with quota, system flag | K8s | before: TestAccKubernetesNamespace_UpgradeFromSDKv2 |
| kubernetes_volume | PVC | K8s | TestAccKubernetesVolume_pvc |
| registry | every registry type, data source, registry access | CE | TestAccRegistry_allTypes |
| registry_password_wo | password_wo out of state, rotation | CE | TestAccRegistry_passwordWriteOnly |
| settings | instance settings (restored afterwards) | CE | TestAccSettings_e2e |
| ssl | replace the server certificate | CE (`ACC_SSL=1`, own job) | TestAccSSL_certificate |
| stack_delete_by_name | delete an absent stack | CE | TestAccStackDeleteByName_absent |
| stack_error_recovery | #147: failed redeploy fails apply, status 4, recovery to 1 | CE | TestAccStack_errorRecovery |
| stack_standalone_file | file stack restricted to a team | CE | TestAccStack_standaloneFileRestricted |
| stack_standalone_repository | Git stack | CE | TestAccStack_standaloneRepository |
| stack_standalone_string | string stack + public resource control | CE | TestAccStack_standaloneStringExec |
| tag | tag + data source | CE | TestAccTag_lookup |
| user-team-teammembership | user, team, membership, lookups | CE | TestAccUserTeamMembership_lookup |
| user_admin | adopt the initialised admin | CE | TestAccUserAdmin_initialized |
| user_admin_setup_token | bootstrap with token, converges, adopt without token | fresh CE (`ACC_FRESH_PORTAINER=1`) | TestAccUserAdmin_setupToken |
| user_api_key | key for the session user, raw key once | CE | TestAccUserAPIKey_cycle |
| webhook | service webhook | Swarm | before: TestAccWebhookResource |
| webhook_drift_import | deleted webhook recreated, import, 204 on destroy | CE | TestAccWebhook_driftImport |

## Kept as bash

None. What needed host-level setup moved to `lib/acc-env.sh` (`ACC_K8S`, `ACC_SWARM`, `ACC_FRESH_PORTAINER`) and the
workflows (the license step of be-e2e-test.yml, the SSL job).

## Dropped on purpose

- The Edge job's "start an Edge agent and grep its log for poll" step: it never failed the job (only warned). The
  Edge environment itself (edge_id, address round trip, tags) is covered by TestAccEnvironment_edgeAgentRefresh.
- `terraform fmt -check` of e2e-tests (no HCL left); examples stay checked by the docs/terraform workflows.
- Daily: it used to run the provider released on the registry; it now runs the acceptance tests of the branch it is
  started on (the default branch on schedule). The 2.39 LTS gaps are `accRequireVersion` gates instead of `SKIP_DIRS`.
