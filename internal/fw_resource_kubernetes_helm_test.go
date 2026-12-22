package internal

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// fakeHelm serves the release my-nginx of environment 3.
func fakeHelm(mock *MockServer) *a2Store {
	s := newA2Store()
	mock.On("POST", "/endpoints/3/kubernetes/helm", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		a2Decode(r, &body)
		s.put("my-nginx", map[string]interface{}{"name": body["name"], "namespace": body["namespace"]})
		RespondJSON(http.StatusCreated, map[string]interface{}{})(w, r)
	})
	s.serve(mock, "/endpoints/3/kubernetes/helm/my-nginx", "my-nginx")
	mock.On("DELETE", "/endpoints/3/kubernetes/helm/my-nginx", func(w http.ResponseWriter, r *http.Request) {
		s.del("my-nginx")
		w.WriteHeader(http.StatusNoContent)
	})
	return s
}

const helmConfig = `
resource "portainer_kubernetes_helm" "h" {
  environment_id = 3
  chart          = "nginx"
  name           = "my-nginx"
  namespace      = "web"
  repo           = "https://charts.bitnami.com/bitnami"
  %s
}
`

// TestKubernetesHelm_Lifecycle: the install payload, the ID, a release
// removed outside Terraform planned again, import (with chart/repo/values to
// be configured) and the uninstall with the namespace in the query.
func TestKubernetesHelm_Lifecycle(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	s := fakeHelm(mock)
	config := mockProviderConfig(mock) + fmt.Sprintf(helmConfig, "timeouts {\n    create = \"20m\"\n  }")
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("portainer_kubernetes_helm.h", "id", "3:web:my-nginx"),
					resource.TestCheckResourceAttr("portainer_kubernetes_helm.h", "values", ""),
					a2Check(func() error {
						var body map[string]interface{}
						a2LastBody(t, mock, "POST", "/endpoints/3/kubernetes/helm", &body)
						want := map[string]interface{}{"chart": "nginx", "name": "my-nginx", "namespace": "web", "repo": "https://charts.bitnami.com/bitnami", "values": ""}
						if fmt.Sprint(body) != fmt.Sprint(want) {
							return fmt.Errorf("payload: %v", body)
						}
						if r := mock.FindRequest("GET", "/endpoints/3/kubernetes/helm/my-nginx"); r == nil || r.Query != "namespace=web" {
							return fmt.Errorf("read query: %+v", r)
						}
						return nil
					}),
				),
			},
			{
				// The timeouts change in place.
				Config: mockProviderConfig(mock) + fmt.Sprintf(helmConfig, ""),
			},
			{
				ResourceName:            "portainer_kubernetes_helm.h",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"chart", "repo", "timeouts"},
			},
			{
				PreConfig:          func() { s.del("my-nginx") },
				Config:             mockProviderConfig(mock) + fmt.Sprintf(helmConfig, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{Config: mockProviderConfig(mock) + fmt.Sprintf(helmConfig, "")},
		},
		CheckDestroy: a2Check(func() error {
			var del *RecordedRequest
			for _, r := range mock.Requests() {
				if r.Method == http.MethodDelete {
					del = r
				}
			}
			if del == nil || del.Path != "/endpoints/3/kubernetes/helm/my-nginx" || del.Query != "namespace=web" {
				return fmt.Errorf("uninstall request: %+v", del)
			}
			return nil
		}),
	})
}

func TestKubernetesHelm_Errors(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	mock.On("POST", "/endpoints/3/kubernetes/helm", RespondString(http.StatusBadRequest, "application/json", `{"message":"chart not found"}`))
	mock.On("GET", "/endpoints/3/kubernetes/helm/my-nginx", RespondString(http.StatusInternalServerError, "", "boom"))
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config:      mockProviderConfig(mock) + fmt.Sprintf(helmConfig, ""),
				ExpectError: regexp.MustCompile(`failed to install helm chart`),
			},
			{
				Config:        mockProviderConfig(mock) + fmt.Sprintf(helmConfig, ""),
				ResourceName:  "portainer_kubernetes_helm.h",
				ImportState:   true,
				ImportStateId: "3:web:my-nginx",
				ExpectError:   regexp.MustCompile(`failed to read helm release my-nginx`),
			},
			{
				Config:        mockProviderConfig(mock) + fmt.Sprintf(helmConfig, ""),
				ResourceName:  "portainer_kubernetes_helm.h",
				ImportState:   true,
				ImportStateId: "0:web:my-nginx",
				ExpectError:   regexp.MustCompile(`expected 'envID:namespace:release'`),
			},
		},
	})

	// The uninstall answers anything but 204 with an error, once.
	failing := NewMockServer(t)
	var failOnce atomic.Bool
	failing.On("DELETE", "/endpoints/3/kubernetes/helm/my-nginx", func(w http.ResponseWriter, r *http.Request) {
		if failOnce.CompareAndSwap(true, false) {
			RespondJSON(http.StatusOK, map[string]interface{}{})(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	fakeHelm(failing)
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: mockProviderConfig(failing) + fmt.Sprintf(helmConfig, "")},
			{
				PreConfig:   func() { failOnce.Store(true) },
				Config:      mockProviderConfig(failing) + fmt.Sprintf(helmConfig, ""),
				Destroy:     true,
				ExpectError: regexp.MustCompile(`failed to delete helm release`),
			},
		},
	})
}

func TestKubernetesHelm_UpgradeFromV300(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	fakeHelm(mock)
	a2Upgrade(t, mock, fmt.Sprintf(helmConfig, ""), fmt.Sprintf(helmConfig, `values = "replicaCount: 2"`+"\n  timeouts {\n    create = \"20m\"\n  }"))
}

// TestKubernetesHelm_VersionAtomicRegistry: version, atomic and registryId
// are sent only when configured; a version change upgrades the release in
// place (a POST to the install endpoint), atomic alone calls no API, an exact
// version picks up an upgrade made outside Terraform, and registry_id forces
// a new release.
func TestKubernetesHelm_VersionAtomicRegistry(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	s := newA2Store()
	var posts atomic.Int32
	mock.On("POST", "/endpoints/3/kubernetes/helm", func(w http.ResponseWriter, r *http.Request) {
		posts.Add(1)
		var body map[string]interface{}
		a2Decode(r, &body)
		version, _ := body["version"].(string)
		chart := map[string]interface{}{"metadata": map[string]interface{}{"version": strings.TrimPrefix(version, "~")}}
		s.put("my-nginx", map[string]interface{}{"name": body["name"], "namespace": body["namespace"], "chart": chart})
		RespondJSON(http.StatusCreated, map[string]interface{}{})(w, r)
	})
	s.serve(mock, "/endpoints/3/kubernetes/helm/my-nginx", "my-nginx")
	mock.On("DELETE", "/endpoints/3/kubernetes/helm/my-nginx", func(w http.ResponseWriter, r *http.Request) {
		s.del("my-nginx")
		w.WriteHeader(http.StatusNoContent)
	})
	cfg := func(args string) string { return mockProviderConfig(mock) + fmt.Sprintf(helmConfig, args) }
	lastBody := func() map[string]interface{} {
		var body map[string]interface{}
		a2LastBody(t, mock, "POST", "/endpoints/3/kubernetes/helm", &body)
		return body
	}
	const h = "portainer_kubernetes_helm.h"
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config: cfg("version = \"1.2.3\"\n  atomic = true\n  registry_id = 4"),
				Check: a2Check(func() error {
					body := lastBody()
					if body["version"] != "1.2.3" || body["atomic"] != true || body["registryId"] != float64(4) {
						return fmt.Errorf("install payload: %v", body)
					}
					return nil
				}),
			},
			{Config: cfg("version = \"1.2.3\"\n  atomic = true\n  registry_id = 4"), PlanOnly: true},
			{
				Config: cfg("version = \"1.3.0\"\n  atomic = true\n  registry_id = 4"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(h, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(h, "version", "1.3.0"),
					a2Check(func() error {
						if n := posts.Load(); n != 2 {
							return fmt.Errorf("want the install and one upgrade, got %d POSTs", n)
						}
						if body := lastBody(); body["version"] != "1.3.0" || body["atomic"] != true || body["name"] != "my-nginx" {
							return fmt.Errorf("upgrade payload: %v", body)
						}
						if mock.FindRequest("DELETE", "/endpoints/3/kubernetes/helm/my-nginx") != nil {
							return fmt.Errorf("a version change must not uninstall the release")
						}
						return nil
					}),
				),
			},
			{
				// atomic only matters for the next install or upgrade.
				Config: cfg("version = \"1.3.0\"\n  registry_id = 4"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(h, plancheck.ResourceActionUpdate)},
				},
				Check: a2Check(func() error {
					if n := posts.Load(); n != 2 {
						return fmt.Errorf("changing atomic alone must call no API, got %d POSTs", n)
					}
					return nil
				}),
			},
			{
				// Upgraded outside Terraform: an exact version shows the drift.
				PreConfig: func() {
					chart := map[string]interface{}{"metadata": map[string]interface{}{"version": "1.4.0"}}
					s.put("my-nginx", map[string]interface{}{"name": "my-nginx", "namespace": "web", "chart": chart})
				},
				Config:             cfg("version = \"1.3.0\"\n  registry_id = 4"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// A constraint is not compared with the deployed version.
				Config: cfg("version = \"~1.4\"\n  registry_id = 4"),
			},
			{Config: cfg("version = \"~1.4\"\n  registry_id = 4"), PlanOnly: true},
			{
				Config: cfg("version = \"~1.4\"\n  registry_id = 5"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(h, plancheck.ResourceActionReplace)},
				},
			},
			{
				// Left out: not sent.
				Config: cfg(""),
				Check: a2Check(func() error {
					body := lastBody()
					for _, k := range []string{"version", "atomic", "registryId"} {
						if _, ok := body[k]; ok {
							return fmt.Errorf("%s must be left out when not configured: %v", k, body)
						}
					}
					return nil
				}),
			},
		},
	})
}
