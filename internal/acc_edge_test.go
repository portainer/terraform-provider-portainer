package internal

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Acceptance tests of Edge groups, Edge stacks and Edge agent environments.
// They need Edge compute on, which acc-env.sh turns on; the stacks target a
// static group without environments, as the e2e suites did.

// accEdgeStackCase applies a static Edge group and an Edge stack whose source
// attributes are stack (full cycle).
func accEdgeStackCase(t *testing.T, stack string) {
	t.Helper()
	accStart(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_edge_group" "g" {
  name          = %q
  dynamic       = false
  partial_match = false
  tag_ids       = []
}

resource "portainer_edge_stack" "s" {
  name            = %q
  deployment_type = 0
  edge_groups     = [portainer_edge_group.g.id]
  registries      = []
  environment     = { FOO = "BAR", FOO2 = "test" }
%s
}`, accName("edge-group"), accName("edge-stack"), stack),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair("portainer_edge_stack.s", "edge_groups.0", "portainer_edge_group.g", "id"),
				resource.TestCheckResourceAttr("portainer_edge_stack.s", "environment.FOO", "BAR"),
			),
		}},
		CheckDestroy: accGone(t, "portainer_edge_stack", func(id string, _ map[string]string) string { return "/edge_stacks/" + id }),
	})
}

// TestAccEdgeStack_string: e2e-tests/edge_string.
func TestAccEdgeStack_string(t *testing.T) {
	accEdgeStackCase(t, `
  stack_file_content = <<-EOT
    version: '3'
    services:
      hello-world:
        image: hello-world
  EOT`)
}

// TestAccEdgeStack_file: e2e-tests/edge_file.
func TestAccEdgeStack_file(t *testing.T) {
	accStart(t)
	file := accFile(t, "hello-world.yml", "services:\n    hello-world:\n        image: hello-world\n")
	accEdgeStackCase(t, fmt.Sprintf("  stack_file_path = %q", file))
}

// TestAccEdgeStack_repository: e2e-tests/edge_repository.
func TestAccEdgeStack_repository(t *testing.T) {
	accEdgeStackCase(t, `
  repository_url          = "https://github.com/portainer/terraform-provider-portainer"
  file_path_in_repository = "docker-compose.agent.yml"
  relative_path           = "/mnt/configs"`)
}

// TestAccEnvironment_edgeAgentRefresh: e2e-tests/edge_agent_environment. An
// Edge agent environment with a tag gets an Edge ID (issue #142), and its
// address and Edge ID survive a refresh (issue #136: Portainer stores the
// address as a bare host).
func TestAccEnvironment_edgeAgentRefresh(t *testing.T) {
	accStart(t)
	const addr = "portainer_environment.edge"
	config := accConfig(`
resource "portainer_settings" "edge_compute" {
  enable_edge_compute_features = true
}

resource "portainer_tag" "t" {
  name = %q
}

resource "portainer_environment" "edge" {
  depends_on          = [portainer_settings.edge_compute]
  name                = %q
  environment_address = "http://portainer:9000"
  type                = 4
  tag_ids             = [portainer_tag.t.id]
}`, accName("edge-tag"), accName("edge-agent"))
	var edgeID string
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					accNonEmpty(addr, "edge_id"),
					accNonEmpty(addr, "edge_key"),
					accCapture(addr, "edge_id", &edgeID),
					resource.TestCheckResourceAttr(addr, "environment_address", "http://portainer:9000"),
					resource.TestCheckResourceAttr(addr, "tag_ids.#", "1"),
				),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "environment_address", "http://portainer:9000"),
					resource.TestCheckResourceAttrWith(addr, "edge_id", func(v string) error {
						if v == "" || v != edgeID {
							return fmt.Errorf("edge_id changed on refresh: %q -> %q (issue #142)", edgeID, v)
						}
						return nil
					}),
				),
			},
			{Config: config, PlanOnly: true},
		},
		CheckDestroy: accGone(t, "portainer_environment", func(id string, _ map[string]string) string { return "/endpoints/" + id }),
	})
}
