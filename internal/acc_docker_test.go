package internal

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Acceptance tests of the Docker standalone tier: the local Docker environment
// of a Portainer CE or BE (PORTAINER_ACC_DOCKER_ENV_ID). They replace the
// e2e-tests/ suites named in each comment.

// accAttrWith checks an attribute with a predicate described by what.
func accAttrWith(address, attr, what string, ok func(string) bool) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(address, attr, func(v string) error {
		if !ok(v) {
			return fmt.Errorf("%s = %q, want %s", attr, v, what)
		}
		return nil
	})
}

func accNonEmpty(address, attr string) resource.TestCheckFunc {
	return accAttrWith(address, attr, "a non-empty value", func(v string) bool { return v != "" })
}

func accPositive(address, attr string) resource.TestCheckFunc {
	return accAttrWith(address, attr, "a number above 0", func(v string) bool {
		n, err := strconv.ParseFloat(v, 64)
		return err == nil && n > 0
	})
}

// accContainerRunning waits until the container named name runs on the Docker
// environment env.
func accContainerRunning(t *testing.T, env, name string) {
	t.Helper()
	filters := url.QueryEscape(fmt.Sprintf(`{"name":[%q]}`, name))
	path := fmt.Sprintf("/endpoints/%s/docker/containers/json?all=1&filters=%s", env, filters)
	if !accWaitFor(3*time.Minute, 3*time.Second, func() bool {
		return accJSONString(accJSON(accAPI(t, http.MethodGet, path, nil), 0, "State")) == "running"
	}) {
		t.Fatalf("container %s never ran on environment %s", name, env)
	}
}

// accStackStatus reads the status of a stack (1 active, 2 inactive, 4 error).
func accStackStatus(t *testing.T, id string) string {
	return accJSONString(accJSON(accAPI(t, http.MethodGet, "/stacks/"+id, nil), "Status"))
}

// TestAccDockerNetwork_options: e2e-tests/docker_network (driver options,
// labels and the data source lookup).
func TestAccDockerNetwork_options(t *testing.T) {
	env := accDockerEnvID(t)
	name := accName("net")
	config := accConfig(`
resource "portainer_docker_network" "n" {
  endpoint_id = %[1]s
  name        = %[2]q
  driver      = "bridge"
  internal    = false
  attachable  = false
  ingress     = false
  config_only = false
  config_from = ""
  enable_ipv4 = true
  enable_ipv6 = false
  options = {
    "com.docker.network.bridge.enable_icc"           = "true"
    "com.docker.network.bridge.enable_ip_masquerade" = "true"
  }
  labels = { env = "test", purpose = "terraform" }
}

data "portainer_docker_network" "n" {
  endpoint_id = %[1]s
  name        = portainer_docker_network.n.name
}`, env, name)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: config,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair("data.portainer_docker_network.n", "id", "portainer_docker_network.n", "id"),
				resource.TestCheckResourceAttr("portainer_docker_network.n", "labels.purpose", "terraform"),
			),
		}},
		CheckDestroy: accGone(t, "portainer_docker_network", func(_ string, a map[string]string) string {
			return fmt.Sprintf("/endpoints/%s/docker/networks/%s", env, name)
		}),
	})
}

// TestAccDockerVolume_options: e2e-tests/docker_volume (tmpfs driver options
// and labels).
func TestAccDockerVolume_options(t *testing.T) {
	env := accDockerEnvID(t)
	name := accName("vol")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_docker_volume" "v" {
  endpoint_id = %s
  name        = %q
  driver      = "local"
  driver_opts = { device = "tmpfs", o = "size=100m,uid=1000", type = "tmpfs" }
  labels      = { env = "test", managed = "terraform" }
}`, env, name),
			Check: func(*terraform.State) error {
				v := accAPI(t, http.MethodGet, fmt.Sprintf("/endpoints/%s/docker/volumes/%s", env, name), nil)
				if got := accJSONString(accJSON(v, "Options", "type")); got != "tmpfs" {
					return fmt.Errorf("the volume's type option is %q, want tmpfs", got)
				}
				return nil
			},
		}},
		CheckDestroy: accGone(t, "portainer_docker_volume", func(string, map[string]string) string {
			return fmt.Sprintf("/endpoints/%s/docker/volumes/%s", env, name)
		}),
	})
}

// TestAccDockerPlugin_rclone: e2e-tests/docker_plugin. Installing a plugin
// needs a Linux Docker host with FUSE (CI runners have it).
func TestAccDockerPlugin_rclone(t *testing.T) {
	env := accDockerEnvID(t)
	if os.Getenv("ACC_SKIP_DOCKER_PLUGIN") == "1" {
		t.Skip("ACC_SKIP_DOCKER_PLUGIN=1: this Docker host cannot install plugins")
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_docker_plugin" "rclone" {
  endpoint_id = %s
  remote      = "rclone/docker-volume-rclone"
  name        = "rclone"

  settings {
    name  = "network"
    value = ["host"]
  }
  settings {
    name  = "mount"
    value = ["/var/lib/docker-plugins/rclone/config"]
  }
  settings {
    name  = "mount"
    value = ["/var/lib/docker-plugins/rclone/cache"]
  }
  settings {
    name  = "device"
    value = ["/dev/fuse"]
  }
  settings {
    name  = "capabilities"
    value = ["CAP_SYS_ADMIN"]
  }
}`, env),
			Check: resource.TestCheckResourceAttrSet("portainer_docker_plugin.rclone", "id"),
		}},
	})
}

// TestAccDockerReadOnlyDataSources: e2e-tests/data_docker_readonly and
// e2e-tests/data_endpoint_registries.
func TestAccDockerReadOnlyDataSources(t *testing.T) {
	env := accDockerEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
data "portainer_docker_dashboard" "host" {
  environment_id = %[1]s
}

data "portainer_docker_images" "host" {
  environment_id = %[1]s
  with_usage     = true
}

data "portainer_endpoint_registries" "host" {
  environment_id = %[1]s
}`, env),
			Check: resource.ComposeTestCheckFunc(
				// Portainer itself runs as a container on this host.
				accPositive("data.portainer_docker_dashboard.host", "containers_total"),
				resource.TestCheckResourceAttrSet("data.portainer_docker_images.host", "total_size"),
				resource.TestCheckResourceAttrSet("data.portainer_docker_images.host", "unused_count"),
				resource.TestCheckResourceAttrSet("data.portainer_endpoint_registries.host", "registries.#"),
				// Without dockerhub_registry_id the rate limit is not looked up.
				resource.TestCheckResourceAttr("data.portainer_endpoint_registries.host", "dockerhub_rate_limit", "0"),
			),
		}},
	})
}

// TestAccStack_standaloneStringExec: e2e-tests/stack_standalone_string (with
// its public resource control) and e2e-tests/container_exec, which ran in
// the container of that stack.
func TestAccStack_standaloneStringExec(t *testing.T) {
	env := accDockerEnvID(t)
	name := accName("stack-string")
	stack := fmt.Sprintf(`
resource "portainer_stack" "s" {
  name               = %[1]q
  deployment_type    = "standalone"
  method             = "string"
  endpoint_id        = %[2]s
  stack_file_content = <<-EOT
    version: "3"
    services:
      web:
        image: nginx
  EOT

  env {
    name  = "MY_VAR"
    value = "value"
  }
}

resource "portainer_resource_control" "rc" {
  resource_id         = portainer_stack.s.id
  type                = 6
  administrators_only = false
  public              = true
  teams               = []
  users               = []
}`, name, env)
	exec := fmt.Sprintf(`
resource "portainer_container_exec" "e" {
  endpoint_id  = %s
  service_name = "%s-web-1"
  command      = "ls -alh"
  user         = "root"
}`, env, name)
	var stackID string
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config: accProvider() + stack,
				Check: resource.ComposeTestCheckFunc(
					accCapture("portainer_stack.s", "id", &stackID),
					resource.TestCheckResourceAttr("portainer_resource_control.rc", "public", "true"),
				),
			},
			{
				PreConfig: func() { accContainerRunning(t, env, name+"-web-1") },
				Config:    accProvider() + stack + exec,
				Check:     accNonEmpty("portainer_container_exec.e", "output"),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if status, _ := accAPIRaw(t, http.MethodGet, "/stacks/"+stackID, nil); status != http.StatusNotFound {
				return fmt.Errorf("stack %s still exists (HTTP %d)", stackID, status)
			}
			return nil
		},
	})
}

// TestAccStack_standaloneFileRestricted: e2e-tests/stack_standalone_file, a
// stack from a local file restricted to a team.
func TestAccStack_standaloneFileRestricted(t *testing.T) {
	env := accDockerEnvID(t)
	file := accFile(t, "nginx.yml", "services:\n    web:\n        image: nginx\n")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_team" "access" {
  name = %[1]q
}

resource "portainer_stack" "s" {
  name             = %[2]q
  deployment_type  = "standalone"
  method           = "file"
  endpoint_id      = %[3]s
  stack_file_path  = %[4]q
  ownership        = "restricted"
  authorized_teams = [portainer_team.access.id]

  env {
    name  = "MY_VAR"
    value = "value"
  }
}`, accName("stack-team"), accName("stack-file"), env, file),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("portainer_stack.s", "ownership", "restricted"),
				resource.TestCheckResourceAttrPair("portainer_stack.s", "authorized_teams.0", "portainer_team.access", "id"),
			),
		}},
	})
}

// TestAccStack_standaloneRepository: e2e-tests/stack_standalone_repository.
func TestAccStack_standaloneRepository(t *testing.T) {
	env := accDockerEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_stack" "s" {
  name                      = %q
  deployment_type           = "standalone"
  method                    = "repository"
  endpoint_id               = %s
  repository_url            = "https://github.com/docker/awesome-compose"
  file_path_in_repository   = "plex/compose.yaml"
  repository_reference_name = "refs/heads/master"

  env {
    name  = "MY_VAR"
    value = "value"
  }
}`, accName("stack-repo"), env),
			Check: resource.TestCheckResourceAttrSet("portainer_stack.s", "id"),
		}},
	})
}

// TestAccStack_deploymentFlow: e2e-tests/deployment. A stack from a file,
// then a new image pulled, the service moved to it with portainer_deploy, a
// command run in it and its state checked. portainer_deploy moves the stack to
// another revision on every apply, so the plan is never empty.
func TestAccStack_deploymentFlow(t *testing.T) {
	env := accDockerEnvID(t)
	name := accName("deploy")
	file := accFile(t, "nginx.yml", "services:\n    web:\n        image: nginx:${VERSION}\n")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
# Pulled first (the e2e suite pulled it after the stack): destroy has to
# remove the stack, whose container then runs this image, before the image.
resource "portainer_docker_image" "pull" {
  endpoint_id = %[2]s
  image       = "nginx:1.29"
}

resource "portainer_stack" "s" {
  depends_on      = [portainer_docker_image.pull]
  name            = %[1]q
  deployment_type = "standalone"
  method          = "file"
  endpoint_id     = %[2]s
  stack_file_path = %[3]q

  env {
    name  = "VERSION"
    value = "1.28"
  }
}

resource "portainer_deploy" "deploy" {
  depends_on      = [portainer_stack.s]
  endpoint_id     = %[2]s
  stack_name      = %[1]q
  services_list   = "web"
  revision        = "1.29"
  update_revision = true
  stack_env_var   = "VERSION"
  force_update    = true
  wait            = 10
}

resource "portainer_container_exec" "exec" {
  depends_on   = [portainer_deploy.deploy]
  endpoint_id  = %[2]s
  service_name = "web"
  command      = "nginx -s reload"
  user         = "root"
}

resource "portainer_check" "check" {
  depends_on          = [portainer_container_exec.exec]
  endpoint_id         = %[2]s
  stack_name          = %[1]q
  services_list       = "web"
  revision            = "1.29"
  desired_state       = "running"
  max_retries         = 3
  wait                = 10
  wait_between_checks = 5
}`, name, env, file),
			ExpectNonEmptyPlan: true,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("portainer_docker_image.pull", "image", "nginx:1.29"),
				resource.TestCheckResourceAttrSet("portainer_deploy.deploy", "output"),
				resource.TestCheckResourceAttrSet("portainer_check.check", "output"),
			),
		}},
	})
}

// TestAccStack_errorRecovery: e2e-tests/stack_error_recovery (issue #147). A
// stack whose deployment failed has to stay recoverable through Terraform:
// the failed redeploy fails the apply, Portainer reports the stack in Error
// (status 4), and the next apply with a good image brings it back (status 1).
func TestAccStack_errorRecovery(t *testing.T) {
	env := accDockerEnvID(t)
	name := accName("stack-147")
	config := func(image string) string {
		return accConfig(`
resource "portainer_stack" "s" {
  name               = %q
  deployment_type    = "standalone"
  method             = "string"
  endpoint_id        = %s
  stack_file_content = <<-EOT
    version: "3"
    services:
      web:
        image: %s
  EOT
}`, name, env, image)
	}
	var id string
	awaitStatus := func(want, what string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			var last string
			if accWaitFor(90*time.Second, 2*time.Second, func() bool {
				last = accStackStatus(t, id)
				return last == want
			}) {
				return nil
			}
			return fmt.Errorf("the stack never reached status %s (last seen %s): %s", want, last, what)
		}
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config: config("nginx:1.27-alpine"),
				Check: resource.ComposeTestCheckFunc(
					accCapture("portainer_stack.s", "id", &id),
					awaitStatus("1", "the healthy stack runs"),
				),
			},
			{
				// Portainer 2.39 rejects the update itself; 2.45 deploys
				// asynchronously and the provider reads the failure from the
				// deployment history.
				Config:      config("nginx:tag-that-does-not-exist-147"),
				ExpectError: regexpAny(),
			},
			{
				PreConfig: func() {
					// Before 2.45 Portainer rejects the broken update itself and
					// the stack keeps running: there is no Error to recover from,
					// the apply below only has to succeed.
					if accServerVersionLess(t, "2.45.0") {
						return
					}
					if err := awaitStatus("4", "the stack is in Error, as issue #147 describes")(nil); err != nil {
						t.Fatalf("%v: the recovery below would not exercise #147 (has the broken tag started to resolve?)", err)
					}
				},
				Config: config("nginx:alpine"),
				Check:  awaitStatus("1", "the recovered stack runs again"),
			},
		},
	})
}

// TestAccStackDeleteByName_absent: e2e-tests/stack_delete_by_name. Removing a
// stack that does not exist is the state the resource asks for.
func TestAccStackDeleteByName_absent(t *testing.T) {
	env := accDockerEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_stack_delete_by_name" "absent" {
  name        = %q
  namespace   = "default"
  endpoint_id = %s
  external    = false
}`, accName("absent"), env),
			Check: resource.TestCheckResourceAttrSet("portainer_stack_delete_by_name.absent", "id"),
		}},
	})
}

// TestAccEndpointSettings_security: e2e-tests/endpoint_settings (the security
// switches and a GPU).
func TestAccEndpointSettings_security(t *testing.T) {
	env := accDockerEnvID(t)
	// Destroy keeps the settings; drop the GPU, which other tests do not expect.
	t.Cleanup(func() {
		accAPI(t, http.MethodPut, "/endpoints/"+env+"/settings", map[string]interface{}{"gpus": []string{}})
	})
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_endpoint_settings" "s" {
  endpoint_id           = %s
  enable_gpu_management = false

  security_settings {
    allow_bind_mounts            = true
    allow_container_capabilities = true
    allow_device_mapping         = true
    allow_host_namespace         = true
    allow_privileged_mode        = false
    allow_stack_management       = true
    allow_sysctl_setting         = true
    allow_volume_browser         = true
    enable_host_management       = true
  }

  gpus {
    name  = "nvidia"
    value = "gpu0"
  }
}`, env),
			Check: func(*terraform.State) error {
				e := accAPI(t, http.MethodGet, "/endpoints/"+env, nil)
				if got := accJSONString(accJSON(e, "SecuritySettings", "allowPrivilegedModeForRegularUsers")); got != "false" {
					return fmt.Errorf("allowPrivilegedModeForRegularUsers is %s", got)
				}
				return nil
			},
		}},
	})
}

// TestAccEndpointSettings_driftImport: e2e-tests/endpoint_settings_drift_import.
// A security switch flipped in Portainer shows up in the plan, apply puts it
// back, and the settings import with a clean plan. The values are the ones
// the CI fixture ships with.
func TestAccEndpointSettings_driftImport(t *testing.T) {
	env := accDockerEnvID(t)
	config := accConfig(`
resource "portainer_endpoint_settings" "drift" {
  endpoint_id = %s

  security_settings {
    allow_bind_mounts            = true
    allow_container_capabilities = true
    allow_device_mapping         = true
    allow_host_namespace         = true
    allow_privileged_mode        = true
    allow_stack_management       = true
    allow_sysctl_setting         = true
    allow_security_opt           = false
    allow_volume_browser         = false
    enable_host_management       = false
  }
}`, env)
	const addr = "portainer_endpoint_settings.drift"
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					// Community Edition reads the switches at the top level,
					// Business Edition (3.2 at least) only in securitySettings.
					sec, _ := accJSON(accAPI(t, http.MethodGet, "/endpoints/"+env, nil), "SecuritySettings").(map[string]interface{})
					if sec == nil {
						sec = map[string]interface{}{}
					}
					sec["allowBindMountsForRegularUsers"] = false
					accAPI(t, http.MethodPut, "/endpoints/"+env+"/settings", map[string]interface{}{
						"allowBindMountsForRegularUsers": false,
						"securitySettings":               sec,
					})
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					accUpdate(addr),
					accBeforeEquals(addr, "security_settings.0.allow_bind_mounts", "false"),
				}},
				Check: func(*terraform.State) error {
					got := accJSONString(accJSON(accAPI(t, http.MethodGet, "/endpoints/"+env, nil), "SecuritySettings", "allowBindMountsForRegularUsers"))
					if got != "true" {
						return fmt.Errorf("Portainer still forbids bind mounts after the apply (%s)", got)
					}
					return nil
				},
			},
			{Config: config, ResourceName: addr, ImportState: true, ImportStateVerify: true, ImportStateId: env},
		},
	})
}

// TestAccEndpointRelations_tag: e2e-tests/endpoint_relations. Only tag_ids is
// configured: an empty edge_group_ids would clear the environment's groups.
func TestAccEndpointRelations_tag(t *testing.T) {
	env := accDockerEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_tag" "t" {
  name = %q
}

resource "portainer_endpoint_relations" "r" {
  relation {
    endpoint_id = %s
    tag_ids     = [portainer_tag.t.id]
  }
}`, accName("rel"), env),
			Check: accCheck(func(s *terraform.State) error {
				tag, err := accAttr(s, "portainer_tag.t", "id")
				if err != nil {
					return err
				}
				tags := accJSONString(accJSON(accAPI(t, http.MethodGet, "/endpoints/"+env, nil), "TagIds"))
				if !strings.Contains(","+strings.Trim(tags, "[]")+",", ","+tag+",") {
					return fmt.Errorf("environment %s has tags %s, not %s", env, tags, tag)
				}
				return nil
			}),
		}},
	})
}

// TestAccEndpointGroupMembership_cycle: e2e-tests/endpoint_group_membership.
// The environment joins the group on apply and returns to Unassigned (1) on
// destroy.
func TestAccEndpointGroupMembership_cycle(t *testing.T) {
	env := accDockerEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_endpoint_group" "g" {
  name = %q
}

resource "portainer_endpoint_group_membership" "m" {
  endpoint_group_id = portainer_endpoint_group.g.id
  endpoint_id       = %s
}`, accName("membership"), env),
			Check: accCheck(func(s *terraform.State) error {
				group, err := accAttr(s, "portainer_endpoint_group.g", "id")
				if err != nil {
					return err
				}
				if got := accJSONString(accJSON(accAPI(t, http.MethodGet, "/endpoints/"+env, nil), "GroupId")); got != group {
					return fmt.Errorf("environment %s is in group %s, want %s", env, got, group)
				}
				return nil
			}),
		}},
		CheckDestroy: func(*terraform.State) error {
			if got := accJSONString(accJSON(accAPI(t, http.MethodGet, "/endpoints/"+env, nil), "GroupId")); got != "1" {
				return fmt.Errorf("environment %s is in group %s after destroy, want 1 (Unassigned)", env, got)
			}
			return nil
		},
	})
}

// TestAccEnvironment_dockerTags: e2e-tests/environment_tags, a second Docker
// environment on the local socket with two tags.
func TestAccEnvironment_dockerTags(t *testing.T) {
	accDockerEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_tag" "first" {
  name = %[1]q
}

resource "portainer_tag" "second" {
  name = "%[1]s-2"
}

resource "portainer_environment" "e" {
  name                = %[2]q
  environment_address = "unix:///var/run/docker.sock"
  type                = 1
  tls_enabled         = false
  tag_ids             = [portainer_tag.first.id, portainer_tag.second.id]
}`, accName("env-tag"), accName("env-tags")),
			Check: resource.TestCheckResourceAttr("portainer_environment.e", "tag_ids.#", "2"),
		}},
		CheckDestroy: accGone(t, "portainer_environment", func(id string, _ map[string]string) string { return "/endpoints/" + id }),
	})
}

// TestAccWebhook_driftImport: e2e-tests/webhook_drift_import. A webhook
// deleted in Portainer is planned again, an imported one needs no change, and
// destroy succeeds on the 204 Portainer 2.45 answers.
func TestAccWebhook_driftImport(t *testing.T) {
	env := accDockerEnvID(t)
	service := accName("webhook-service")
	config := accConfig(`
resource "portainer_webhook" "drift" {
  endpoint_id  = %s
  resource_id  = %q
  webhook_type = 1
}`, env, service)
	const addr = "portainer_webhook.drift"
	var id string
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: config, Check: accCapture(addr, "id", &id)},
			{
				PreConfig:        func() { accAPI(t, http.MethodDelete, "/webhooks/"+id, nil) },
				Config:           config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{accCreate(addr)}},
			},
			{
				Config: config, ResourceName: addr, ImportState: true, ImportStateVerify: true,
				// Business Edition lists webhooks only per environment and
				// resource, so it imports by <endpoint_id>:<resource_id>:<id>.
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					id, err := accAttr(s, addr, "id")
					if err != nil || !accIsBE() {
						return id, err
					}
					return env + ":" + service + ":" + id, nil
				},
				// Optional and computed: the import reads Portainer's 0.
				ImportStateVerifyIgnore: []string{"registry_id"},
			},
		},
	})
}

// TestAccDockerContainerRecreate: portainer_docker_container_recreate
// recreates a container of the local Docker environment by name; the new
// container runs under the same name with a new ID.
func TestAccDockerContainerRecreate(t *testing.T) {
	env := accDockerEnvID(t)
	name := accName("recreate")
	// The pull answers a stream of progress objects, not one JSON value.
	if status, out := accAPIRaw(t, http.MethodPost, fmt.Sprintf("/endpoints/%s/docker/images/create?fromImage=busybox&tag=1.36", env), nil); status >= 400 {
		t.Fatalf("pulling busybox:1.36: HTTP %d: %s", status, out)
	}
	created := accAPI(t, http.MethodPost, fmt.Sprintf("/endpoints/%s/docker/containers/create?name=%s", env, name),
		map[string]interface{}{"Image": "busybox:1.36", "Cmd": []string{"sleep", "86400"}})
	oldID := accJSONString(accJSON(created, "Id"))
	t.Cleanup(func() {
		accAPIRaw(t, http.MethodDelete, fmt.Sprintf("/endpoints/%s/docker/containers/%s?force=true", env, name), nil)
	})
	accAPI(t, http.MethodPost, fmt.Sprintf("/endpoints/%s/docker/containers/%s/start", env, oldID), nil)
	accContainerRunning(t, env, name)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_docker_container_recreate" "r" {
  environment_id = %[1]s
  container      = %[2]q
}`, env, name),
			Check: resource.ComposeTestCheckFunc(
				accAttrWith("portainer_docker_container_recreate.r", "new_container_id", "a new container ID", func(v string) bool {
					return v != "" && v != oldID
				}),
				accCheck(func(*terraform.State) error {
					accContainerRunning(t, env, name)
					return nil
				}),
			),
		}},
	})
}
