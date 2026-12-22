package internal

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func dockerContainerRecreateHCL(extra string) string {
	return fmt.Sprintf(`
resource "portainer_docker_container_recreate" "r" {
  environment_id = 2
  container      = "web"
  %s
}
`, extra)
}

func dockerRecreateCount(mock *MockServer) int {
	n := 0
	for _, r := range mock.Requests() {
		if r.Method == http.MethodPost && r.Path == "/docker/2/containers/web/recreate" {
			n++
		}
	}
	return n
}

// TestDockerContainerRecreate_Lifecycle: the recreate sends pull_image and
// the agent target, records the new container, stays put on the next plan
// and runs again when a trigger changes.
func TestDockerContainerRecreate_Lifecycle(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	mock.On("POST", "/docker/2/containers/web/recreate", RespondJSON(http.StatusOK, map[string]interface{}{"Id": "new123"}))

	first := `pull_image = true
  node_name  = "node-1"
  triggers   = { image = "1" }`
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config: mockProviderConfig(mock) + dockerContainerRecreateHCL(first),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("portainer_docker_container_recreate.r", "id", regexp.MustCompile(`^2/web/recreate-\d+$`)),
					resource.TestCheckResourceAttr("portainer_docker_container_recreate.r", "new_container_id", "new123"),
					func(*terraform.State) error {
						req := mock.FindRequest("POST", "/docker/2/containers/web/recreate")
						if req == nil {
							return fmt.Errorf("no recreate request")
						}
						if string(req.Body) != `{"PullImage":true}` {
							return fmt.Errorf("unexpected body %s", req.Body)
						}
						if got := req.Headers.Get("X-PortainerAgent-Target"); got != "node-1" {
							return fmt.Errorf("agent target header %q, want node-1", got)
						}
						return nil
					},
				),
			},
			{
				Config: mockProviderConfig(mock) + dockerContainerRecreateHCL(first),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: mockProviderConfig(mock) + dockerContainerRecreateHCL(`triggers = { image = "2" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("portainer_docker_container_recreate.r", plancheck.ResourceActionReplace)},
				},
				Check: func(*terraform.State) error {
					if n := dockerRecreateCount(mock); n != 2 {
						return fmt.Errorf("a changed trigger must recreate again, got %d recreates", n)
					}
					req := mock.Requests()[len(mock.Requests())-1]
					if string(req.Body) != `{"PullImage":false}` || req.Headers.Get("X-PortainerAgent-Target") != "" {
						return fmt.Errorf("unexpected second recreate %s %v", req.Body, req.Headers)
					}
					return nil
				},
			},
		},
	})
}

// TestDockerContainerRecreate_Error: a container Portainer cannot find fails
// the apply with the container and environment named.
func TestDockerContainerRecreate_Error(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	mock.On("POST", "/docker/2/containers/web/recreate", RespondString(http.StatusNotFound, "", `{"message":"Environment or container not found"}`))
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config:      mockProviderConfig(mock) + dockerContainerRecreateHCL(""),
			ExpectError: regexp.MustCompile(`failed to recreate container web in environment 2`),
		}},
	})
}
