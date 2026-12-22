package internal

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// Acceptance tests of what only Portainer Business Edition accepts. They
// replace the e2e-tests/be_* suites and e2e-tests/lib/be-run.sh; CI runs them
// in be-e2e-test.yml against portainer-ee 2.45, 3.0 and 3.1 with a license
// (PORTAINER_ACC_BE=1). Without it they skip.

// accBE skips a test of a Business Edition API on Community Edition.
func accBE(t *testing.T, what string) {
	t.Helper()
	accStart(t)
	accRequireBE(t, what)
}

// TestAccLicenses_writeOnly: e2e-tests/be_license. The key goes in through
// key_wo and never reaches the state. Destroy removes the license again, so
// the workflow runs this test on its own, before it licenses the instance for
// the others: it needs PORTAINER_ACC_BE_LICENSE, which the main run leaves out.
func TestAccLicenses_writeOnly(t *testing.T) {
	accBE(t, "licenses")
	key := accEnv(t, "PORTAINER_ACC_BE_LICENSE", "a Business Edition license key (destroy removes it from the instance)")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		// Write-only attributes and ephemeral variables.
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		Steps: []resource.TestStep{{
			ConfigVariables: config.Variables{"license_key": config.StringVariable(key)},
			Config: accProvider() + `
variable "license_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "portainer_licenses" "be" {
  key_wo         = var.license_key
  key_wo_version = 1
}`,
			Check: accNotInState(key),
		}},
	})
}

// TestAccSettings_beKubernetesSwitches: e2e-tests/be_settings_kube. The second
// step turns the switches back off.
func TestAccSettings_beKubernetesSwitches(t *testing.T) {
	accBE(t, "the disable_kube_* settings")
	cfg := func(v bool) string {
		return accConfig(`
resource "portainer_settings" "be" {
  disable_kube_roles_sync     = %[1]t
  disable_kube_shell          = %[1]t
  disable_kubeconfig_download = %[1]t
}`, v)
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: cfg(true), Check: resource.TestCheckResourceAttr("portainer_settings.be", "disable_kube_shell", "true")},
			{Config: cfg(false), Check: resource.TestCheckResourceAttr("portainer_settings.be", "disable_kube_shell", "false")},
		},
	})
}

// TestAccCloudCredentials_rename: e2e-tests/be_cloud_credentials (create, then
// a rename that converges).
func TestAccCloudCredentials_rename(t *testing.T) {
	accBE(t, "cloud credentials")
	name := accName("aws")
	cfg := func(n string) string {
		return accConfig(`
resource "portainer_cloud_credentials" "be" {
  name           = %q
  cloud_provider = "aws"
  credentials = {
    accessKeyId     = "AKIAE2EEXAMPLE"
    secretAccessKey = "e2e-example-secret"
    region          = "eu-central-1"
  }
}`, n)
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: cfg(name)},
			{Config: cfg(name + "-renamed"), Check: resource.TestCheckResourceAttr("portainer_cloud_credentials.be", "name", name+"-renamed")},
		},
	})
}

// TestAccEndpointSettings_beChangeWindow: e2e-tests/be_endpoint_settings.
func TestAccEndpointSettings_beChangeWindow(t *testing.T) {
	accBE(t, "change windows and deployment options")
	env := accDockerEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_endpoint_settings" "be" {
  endpoint_id = %s

  change_window {
    enabled    = true
    start_time = "22:00"
    end_time   = "02:00"
  }

  deployment_options {
    override_global_options = true
    hide_add_with_form      = true
    hide_file_upload        = false
    hide_web_editor         = false
  }
}`, env),
			Check: resource.TestCheckResourceAttr("portainer_endpoint_settings.be", "change_window.0.start_time", "22:00"),
		}},
	})
}

// TestAccWebhook_beContainer: e2e-tests/be_container_webhook. Container
// webhooks (type 2) exist only in Business Edition.
func TestAccWebhook_beContainer(t *testing.T) {
	accBE(t, "container webhooks")
	env := accDockerEnvID(t)
	container := accEnv(t, "PORTAINER_ACC_CONTAINER", "a running container (acc-env.sh with ACC_SWARM=1)")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_webhook" "be" {
  endpoint_id  = %s
  resource_id  = %q
  webhook_type = 2
}`, env, container),
			Check: accNonEmpty("portainer_webhook.be", "token"),
		}},
	})
}

// TestAccAlertingRule_adoptAndCustom: e2e-tests/be_alerting. A predefined rule
// adopted by ID and a custom rule; an update keeps what the configuration does
// not set, and destroy deletes the custom rule only.
func TestAccAlertingRule_adoptAndCustom(t *testing.T) {
	accBE(t, "alerting rules")
	name := accName("custom")
	cfg := func(threshold int) string {
		return accConfig(`
data "portainer_alerting_rules" "all" {}

locals {
  adoptable = [for r in data.portainer_alerting_rules.all.rules : r if r.is_editable]
}

resource "portainer_alerting_rule" "adopted" {
  rule_id   = local.adoptable[0].rule_id
  enabled   = true
  threshold = %[1]d
}

resource "portainer_alerting_rule" "custom" {
  name                 = %[2]q
  enabled              = true
  category             = "environment"
  severity             = "warning"
  metric_type          = "percentage"
  promql_expr          = "100 - (avg(rate(node_cpu_seconds_total{mode=\"idle\"}[5m])) * 100)"
  condition_operator   = ">"
  threshold            = %[1]d
  for_duration_minutes = 10
}`, threshold, name)
	}
	var adopted, custom string
	template := func() string {
		r := accAPI(t, http.MethodGet, "/observability/alerting/rules/"+adopted, nil)
		return accJSONString(accJSON(r, "promqlTemplate")) + "|" + accJSONString(accJSON(r, "tiers")) + "|" + accJSONString(accJSON(r, "name"))
	}
	var before string
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config: cfg(85),
				Check: resource.ComposeTestCheckFunc(
					accCapture("portainer_alerting_rule.adopted", "rule_id", &adopted),
					accCapture("portainer_alerting_rule.custom", "rule_id", &custom),
					func(*terraform.State) error { before = template(); return nil },
				),
			},
			{
				Config: cfg(77),
				Check: func(*terraform.State) error {
					if after := template(); after != before {
						return fmt.Errorf("the update of the adopted rule changed fields it does not configure: %s -> %s", before, after)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if status, body := accAPIRaw(t, http.MethodGet, "/observability/alerting/rules/"+adopted, nil); status >= 400 {
				return fmt.Errorf("the adopted rule was deleted (HTTP %d): %s", status, body)
			}
			if status, _ := accAPIRaw(t, http.MethodGet, "/observability/alerting/rules/"+custom, nil); status < 400 {
				return fmt.Errorf("the custom rule %s was not deleted", custom)
			}
			return nil
		},
	})
}

// TestAccGitopsWorkflow_edgeStack: e2e-tests/be_gitops, an Edge stack workflow
// as on 2.45, which has to behave the same on 3.x.
func TestAccGitopsWorkflow_edgeStack(t *testing.T) {
	accBE(t, "GitOps workflows")
	p := accName("gitops")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_edge_group" "g" {
  name    = %[1]q
  dynamic = false
}

resource "portainer_gitops_source" "s" {
  url      = "https://github.com/portainer/terraform-provider-portainer"
  name     = %[1]q
  interval = "1h"
  public   = true
}

resource "portainer_gitops_workflow" "w" {
  name       = %[1]q
  on_destroy = "destroy"

  artifact {
    name            = "e2e-agent"
    type            = "edgeStack"
    deployment_type = "compose"
    edge_group_ids  = [tonumber(portainer_edge_group.g.id)]

    file {
      source_id = tonumber(portainer_gitops_source.s.id)
      path      = "docker-compose.agent.yml"
      ref       = "refs/heads/main"
    }
  }
}`, p),
			Check: resource.TestCheckResourceAttrSet("portainer_gitops_workflow.w", "workflow_id"),
		}},
	})
}

// TestAccKubernetesScopedKubeconfig_issue: e2e-tests/be_scoped_kubeconfig.
func TestAccKubernetesScopedKubeconfig_issue(t *testing.T) {
	accBE(t, "scoped kubeconfigs")
	env := accK8sEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_kubernetes_scoped_kubeconfig" "k" {
  environment_id = %s
  namespaces     = ["default"]
  expiry_seconds = 86400
  description    = %q
}`, env, accName("kubeconfig")),
			Check: accNonEmpty("portainer_kubernetes_scoped_kubeconfig.k", "kubeconfig"),
		}},
	})
}

// accBE30 skips a test of what Business Edition 3.0 added, and returns the
// Kubernetes environment (an Edge agent in k3d, be-k8s-setup.sh).
func accBE30(t *testing.T, what string) string {
	t.Helper()
	accBE(t, what)
	env := accK8sEnvID(t)
	accRequireVersion(t, "3.0.0", what)
	return env
}

// TestAccBE30DataSources: e2e-tests/be_data_sources_30, the read-only APIs new
// in 3.0.
func TestAccBE30DataSources(t *testing.T) {
	env := accBE30(t, "the 3.0 data sources")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
data "portainer_system" "this" {}
data "portainer_addon_catalog" "catalog" {}
data "portainer_kubesolo_versions" "this" {}
data "portainer_kubesolo_offline_bundles" "this" {}
data "portainer_kubernetes_scoped_kubeconfigs" "all" {}

data "portainer_kubernetes_namespace_access" "default" {
  endpoint_id  = %s
  namespace_id = "default"
}`, env),
			Check: resource.ComposeTestCheckFunc(
				accNonEmpty("data.portainer_system.this", "server_edition"),
				accNonEmpty("data.portainer_kubesolo_versions.this", "bundled"),
			),
		}},
	})
}

// TestAccKubernetesGateway_listenerUpdate: e2e-tests/be_gateway. A gateway of
// the first GatewayClass (be-k8s-setup.sh installs one) with an HTTP route; a
// listener change updates it in place.
func TestAccKubernetesGateway_listenerUpdate(t *testing.T) {
	env := accBE30(t, "the Gateway API")
	name := accName("gw")
	cfg := func(port int) string {
		return accConfig(`
data "portainer_kubernetes_gateway_classes" "all" {
  environment_id = %[1]s
}

resource "portainer_kubernetes_gateway" "g" {
  environment_id = %[1]s
  namespace      = "default"
  name           = %[2]q
  class_name     = data.portainer_kubernetes_gateway_classes.all.gateway_classes[0].name

  listener {
    name     = "http"
    port     = %[3]d
    protocol = "HTTP"
  }
}

resource "portainer_kubernetes_gateway_http_route" "r" {
  environment_id = %[1]s
  namespace      = "default"
  name           = %[2]q
  hostnames      = ["app.example.com"]

  parent_ref {
    name         = portainer_kubernetes_gateway.g.name
    section_name = "http"
  }

  rule {
    match {
      path_type  = "PathPrefix"
      path_value = "/"
    }

    backend_ref {
      name = "kubernetes"
      port = 443
    }
  }
}`, env, name, port)
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: cfg(80)},
			{
				Config:           cfg(8080),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{accUpdate("portainer_kubernetes_gateway.g")}},
				Check:            resource.TestCheckResourceAttr("portainer_kubernetes_gateway.g", "listener.0.port", "8080"),
			},
		},
	})
}

// TestAccGitopsWorkflow_reconcileEngine: e2e-tests/be_reconcile, a workflow on
// the 3.0 reconcile engine deploying a public manifest to k3d, and a forced
// reconcile.
func TestAccGitopsWorkflow_reconcileEngine(t *testing.T) {
	env := accBE30(t, "the reconcile engine")
	p := accName("reconcile")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_gitops_source" "s" {
  url      = "https://github.com/stefanprodan/podinfo"
  name     = %[1]q
  interval = "1h"
  public   = true
}

resource "portainer_gitops_workflow" "w" {
  name               = %[1]q
  engine             = "reconcile"
  reconcile_interval = "10m"
  on_destroy         = "destroy"

  artifact {
    name            = "podinfo"
    deployment_type = "kubernetes"
    environment_ids = [%[2]s]

    file {
      source_id = tonumber(portainer_gitops_source.s.id)
      path      = "kustomize/deployment.yaml"
      ref       = "refs/heads/master"
    }

    config {
      drift_mode       = "warn"
      kubernetes_prune = true
    }
  }
}

resource "portainer_gitops_workflow_reconcile" "r" {
  workflow_id = portainer_gitops_workflow.w.workflow_id
  triggers    = { run = "1" }
}`, p, env),
			Check: resource.TestCheckResourceAttrSet("portainer_gitops_workflow_reconcile.r", "id"),
		}},
	})
}

// TestAccD2KEnvironment_volumeImport: e2e-tests/be_d2k. A D2K environment on
// k3d, a Docker volume on it, and an import by the environment ID.
func TestAccD2KEnvironment_volumeImport(t *testing.T) {
	env := accBE30(t, "D2K")
	name := accName("d2k")
	cfg := accConfig(`
resource "portainer_d2k_environment" "e2e" {
  parent_environment_id = %[1]s
  name                  = "e2e"
  environment_name      = %[2]q
  swarm_mode            = false
}

resource "portainer_docker_volume" "e2e" {
  endpoint_id = portainer_d2k_environment.e2e.environment_id
  name        = "%[2]s-volume"
}`, env, name)
	const addr = "portainer_d2k_environment.e2e"
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: cfg, Check: resource.TestCheckResourceAttrSet(addr, "environment_id")},
			{
				Config: cfg, ResourceName: addr, ImportState: true, ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) { return accAttr(s, addr, "environment_id") },
			},
		},
	})
}

// TestAccKubernetes30_pruneQuotaAuth: e2e-tests/be_kubernetes_30. Prune on a
// Git stack and its webhook (202 since 3.0), namespace quotas with their
// effective ceiling, and how a user last authenticated.
func TestAccKubernetes30_pruneQuotaAuth(t *testing.T) {
	env := accBE30(t, "the 3.0 Kubernetes fields")
	user := os.Getenv("PORTAINER_ACC_ADMIN_USERNAME")
	if user == "" {
		user = "admin"
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_stack" "s" {
  name                      = %[2]q
  deployment_type           = "kubernetes"
  method                    = "repository"
  endpoint_id               = %[1]s
  repository_url            = "https://github.com/stefanprodan/podinfo"
  repository_reference_name = "refs/heads/master"
  file_path_in_repository   = "kustomize/deployment.yaml"
  namespace                 = "default"
  stack_webhook             = true
  kubernetes_prune          = true
}

resource "portainer_stack_webhook" "w" {
  webhook_id = portainer_stack.s.webhook_id
}

resource "portainer_kubernetes_namespace" "n" {
  environment_id = %[1]s
  name           = %[3]q
  resource_quota = {
    cpu_request    = "500m"
    cpu_limit      = "1000m"
    memory_request = "64Mi"
    memory_limit   = "256Mi"
  }
}

data "portainer_user" "admin" {
  username = %[4]q
}`, env, accName("k8s-prune"), accName("quota"), user),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet("portainer_kubernetes_namespace.n", "effective_ceiling.#"),
				resource.TestCheckResourceAttrSet("data.portainer_user.admin", "id"),
			),
		}},
	})
}
