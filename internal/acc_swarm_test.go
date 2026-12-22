package internal

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Acceptance tests of the Swarm tier: PORTAINER_ACC_SWARM_ENV_ID names a
// Docker environment of a Swarm manager (acc-env.sh with ACC_SWARM=1).

// TestAccDockerConfig_labelsTemplating: e2e-tests/docker_config.
func TestAccDockerConfig_labelsTemplating(t *testing.T) {
	env := accSwarmEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_docker_config" "c" {
  endpoint_id = %s
  name        = %q
  data        = base64encode("THIS IS NOT A REAL CERTIFICATE\n")
  labels      = { property1 = "string", property2 = "string", foo = "bar" }
  templating = {
    name    = "some-driver"
    OptionA = "value for driver-specific option A"
    OptionB = "value for driver-specific option B"
  }
}`, env, accName("config")),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("portainer_docker_config.c", "labels.foo", "bar"),
				resource.TestCheckResourceAttr("portainer_docker_config.c", "templating.name", "some-driver"),
			),
		}},
		CheckDestroy: accGone(t, "portainer_docker_config", func(id string, _ map[string]string) string {
			return fmt.Sprintf("/endpoints/%s/docker/configs/%s", env, id)
		}),
	})
}

// TestAccDockerSecret_resourceControl: e2e-tests/docker_secret, a secret
// restricted to a team through its resource control (type 5).
func TestAccDockerSecret_resourceControl(t *testing.T) {
	env := accSwarmEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_docker_secret" "s" {
  endpoint_id = %s
  name        = %q
  data        = base64encode("THIS IS NOT A REAL CERTIFICATE\n")
  labels      = { "com.example.some-label" = "some-value" }
  templating = {
    name    = "some-driver"
    OptionA = "value for driver-specific option A"
  }
}

resource "portainer_team" "t" {
  name = %q
}

resource "portainer_resource_control" "rc" {
  resource_control_id = portainer_docker_secret.s.resource_control_id
  type                = 5
  administrators_only = false
  public              = false
  teams               = [portainer_team.t.id]
}`, env, accName("secret"), accName("secret-team")),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet("portainer_docker_secret.s", "resource_control_id"),
				resource.TestCheckResourceAttrPair("portainer_resource_control.rc", "teams.0", "portainer_team.t", "id"),
			),
		}},
		CheckDestroy: accGone(t, "portainer_docker_secret", func(id string, _ map[string]string) string {
			return fmt.Sprintf("/endpoints/%s/docker/secrets/%s", env, id)
		}),
	})
}

// TestAccStack_swarmString: e2e-tests/stack_swarm_string and
// e2e-tests/endpoint_swarm_stack, which applied the same Swarm stack.
func TestAccStack_swarmString(t *testing.T) {
	env := accSwarmEnvID(t)
	var id string
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_stack" "s" {
  name               = %q
  deployment_type    = "swarm"
  method             = "string"
  endpoint_id        = %s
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
}`, accName("swarm"), env),
			Check: resource.ComposeTestCheckFunc(
				accCapture("portainer_stack.s", "id", &id),
				func(*terraform.State) error {
					if got := accJSONString(accJSON(accAPI(t, http.MethodGet, "/stacks/"+id, nil), "Type")); got != "1" {
						return fmt.Errorf("stack type %s, want 1 (Swarm)", got)
					}
					return nil
				},
			),
		}},
	})
}
