package internal

import (
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// k8sPartsCase is a Kubernetes resource with a k8sPartsIdentity and, when
// list is set, its list resource, run against the resource's fake API.
type k8sPartsCase struct {
	typ   string
	setup func(m *MockServer)
	// config is the resource block, named "r".
	config   string
	identity map[string]knownvalue.Check
	// importChanges: the plan after an import (by ID or identity) is not
	// empty, as the importer does not read back every argument.
	importChanges bool

	// The list resource: list is the config block of a list that finds
	// the object, miss one that finds nothing ("" without a list resource).
	list, miss string
	display    string
	values     map[string]knownvalue.Check
}

// testK8sPartsIdentity: the identity is stored on create and the resource
// imports by identity (an import block with `identity = { ... }`).
func testK8sPartsIdentity(t *testing.T, c k8sPartsCase) {
	t.Helper()
	mock := NewMockServer(t)
	c.setup(mock)
	addr := c.typ + ".r"
	config := mockProviderConfig(mock) + c.config
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0), skipOnOpenTofuIdentity},
		Steps: []resource.TestStep{
			{
				Config:            config,
				ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectIdentity(addr, c.identity)},
			},
			{
				Config:             config,
				ResourceName:       addr,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithResourceIdentity,
				ExpectNonEmptyPlan: c.importChanges,
			},
			{
				// The same as an import by ID.
				Config:             config,
				ResourceName:       addr,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: c.importChanges,
			},
		},
	})
}

// testK8sPartsList: `terraform query` lists the created object with its
// identity and, with include_resource, the state Read builds after an
// import; a filter that matches nothing lists nothing.
func testK8sPartsList(t *testing.T, c k8sPartsCase) {
	t.Helper()
	mock := NewMockServer(t)
	c.setup(mock)
	query := fmt.Sprintf(`
list %[1]q "all" {
  provider         = portainer
  include_resource = true
  config {
    %[2]s
  }
}

list %[1]q "match" {
  provider = portainer
  config {
    %[2]s
  }
}

list %[1]q "miss" {
  provider = portainer
  config {
    %[3]s
  }
}
`, c.typ, c.list, c.miss)
	byName := queryfilter.ByDisplayName(knownvalue.StringExact(c.display))
	values := make([]querycheck.KnownValueCheck, 0, len(c.values))
	for k, v := range c.values {
		values = append(values, querycheck.KnownValueCheck{Path: tfjsonpath.New(k), KnownValue: v})
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0), skipOnOpenTofuList},
		Steps: []resource.TestStep{
			{Config: mockProviderConfig(mock) + c.config},
			{
				Query:  true,
				Config: query,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength(c.typ+".all", 1),
					querycheck.ExpectResourceDisplayName(c.typ+".all", byName, knownvalue.StringExact(c.display)),
					querycheck.ExpectResourceKnownValues(c.typ+".all", byName, values),
					querycheck.ExpectLength(c.typ+".match", 1),
					querycheck.ExpectIdentity(c.typ+".match", c.identity),
					querycheck.ExpectLength(c.typ+".miss", 0),
				},
			},
		},
	})
}

// k8sEmptyItems answers a Kubernetes list that finds nothing.
var k8sEmptyItems = RespondJSON(http.StatusOK, map[string]interface{}{"items": []interface{}{}})

// serveNamespaceList answers GET /kubernetes/1/namespaces from the fake,
// with the system namespace kube-system besides.
func (f *fakeNamespaces) serveList(mock *MockServer) {
	mock.On("GET", "/kubernetes/1/namespaces", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		out := make([]map[string]interface{}, 0, 1+len(f.ns))
		out = append(out, map[string]interface{}{"Name": "kube-system", "IsSystem": true})
		for name := range f.ns {
			out = append(out, map[string]interface{}{"Name": name, "IsSystem": false})
		}
		RespondJSON(http.StatusOK, out)(w, r)
	})
}

var k8sNamespaceCase = k8sPartsCase{
	typ: "portainer_kubernetes_namespace",
	setup: func(m *MockServer) {
		f := newFakeNamespaces(m, false)
		f.serve(m, "ns1")
		f.serveList(m)
	},
	config: `resource "portainer_kubernetes_namespace" "r" {
  environment_id = 1
  name           = "ns1"
}`,
	identity: map[string]knownvalue.Check{
		"environment_id": knownvalue.Int64Exact(1),
		"name":           knownvalue.StringExact("ns1"),
	},
	list: `environment_id = 1`,
	miss: `environment_id = 1
    name           = "other"`,
	display: "ns1",
	values: map[string]knownvalue.Check{
		"id":             knownvalue.StringExact("1:ns1"),
		"environment_id": knownvalue.Int64Exact(1),
		"name":           knownvalue.StringExact("ns1"),
		"owner":          knownvalue.StringExact(""),
	},
}

func TestKubernetesNamespace_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sNamespaceCase)
}

func TestKubernetesNamespace_List(t *testing.T) {
	t.Parallel()
	testK8sPartsList(t, k8sNamespaceCase)
}

// TestKubernetesNamespace_ListIncludeSystem: system namespaces are listed
// only with include_system.
func TestKubernetesNamespace_ListIncludeSystem(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	k8sNamespaceCase.setup(mock)
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0), skipOnOpenTofuList},
		Steps: []resource.TestStep{
			{Config: mockProviderConfig(mock) + k8sNamespaceCase.config},
			{
				Query: true,
				Config: `
list "portainer_kubernetes_namespace" "all" {
  provider = portainer
  config {
    environment_id = 1
    include_system = true
  }
}
`,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("portainer_kubernetes_namespace.all", 2),
					querycheck.ExpectIdentity("portainer_kubernetes_namespace.all", map[string]knownvalue.Check{
						"environment_id": knownvalue.Int64Exact(1),
						"name":           knownvalue.StringExact("kube-system"),
					}),
				},
			},
		},
	})
}

// TestKubernetesNamespace_IdentityFollowsRename: a rename is an in-place
// update, and the identity follows the new ID.
func TestKubernetesNamespace_IdentityFollowsRename(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	f := newFakeNamespaces(mock, false)
	f.serve(mock, "ns1", "ns2")
	config := func(name string) string {
		return mockProviderConfig(mock) + fmt.Sprintf(`resource "portainer_kubernetes_namespace" "r" {
  environment_id = 1
  name           = %q
}`, name)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0), skipOnOpenTofuIdentity},
		Steps: []resource.TestStep{
			{Config: config("ns1")},
			{
				Config: config("ns2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("portainer_kubernetes_namespace.r", plancheck.ResourceActionUpdate),
				}},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentity("portainer_kubernetes_namespace.r", map[string]knownvalue.Check{
						"environment_id": knownvalue.Int64Exact(1),
						"name":           knownvalue.StringExact("ns2"),
					}),
				},
			},
		},
	})
}

// TestKubernetesNamespace_IdentityAfterUpgradeFromV300: state written by
// v3.0.0 has no identity; the first refresh stores it and plans nothing.
func TestKubernetesNamespace_IdentityAfterUpgradeFromV300(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	k8sNamespaceCase.setup(mock)
	config := mockProviderConfig(mock) + k8sNamespaceCase.config
	resource.Test(t, resource.TestCase{
		IsUnitTest:             true,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0), skipOnOpenTofuIdentity},
		Steps: []resource.TestStep{
			{ExternalProviders: previousRelease, Config: config},
			{
				ProtoV5ProviderFactories: testProtoV5Factories,
				Config:                   config,
				ConfigPlanChecks:         resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				ConfigStateChecks:        []statecheck.StateCheck{statecheck.ExpectIdentity("portainer_kubernetes_namespace.r", k8sNamespaceCase.identity)},
			},
		},
	})
}

var k8sHelmCase = k8sPartsCase{
	typ: "portainer_kubernetes_helm",
	setup: func(m *MockServer) {
		s := fakeHelm(m)
		m.On("GET", "/endpoints/3/kubernetes/helm", func(w http.ResponseWriter, r *http.Request) {
			out := []map[string]interface{}{}
			if v, ok := s.get("my-nginx"); ok {
				rel := v.(map[string]interface{})
				if ns := r.URL.Query().Get("namespace"); ns == "" || ns == rel["namespace"] {
					out = append(out, map[string]interface{}{"name": rel["name"], "namespace": rel["namespace"], "chart": "nginx-15.0.0"})
				}
			}
			RespondJSON(http.StatusOK, out)(w, r)
		})
	},
	config: strings.Replace(fmt.Sprintf(helmConfig, ""), `"h"`, `"r"`, 1),
	identity: map[string]knownvalue.Check{
		"environment_id": knownvalue.Int64Exact(3),
		"namespace":      knownvalue.StringExact("web"),
		"name":           knownvalue.StringExact("my-nginx"),
	},
	// chart, repo and values are not read back.
	importChanges: true,
	list:          `environment_id = 3`,
	miss: `environment_id = 3
    namespace      = "other"`,
	display: "web/my-nginx",
	values: map[string]knownvalue.Check{
		"id":     knownvalue.StringExact("3:web:my-nginx"),
		"name":   knownvalue.StringExact("my-nginx"),
		"values": knownvalue.StringExact(""),
		"chart":  knownvalue.Null(),
	},
}

func TestKubernetesHelm_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sHelmCase)
}

func TestKubernetesHelm_List(t *testing.T) {
	t.Parallel()
	testK8sPartsList(t, k8sHelmCase)
}

// serveIngressList answers the Kubernetes lists of Ingresses from the fake.
func serveIngressList(m *MockServer, s *a2Store) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		keys := make([]string, 0, len(s.docs))
		for k := range s.docs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		items := make([]interface{}, 0, len(keys))
		for _, k := range keys {
			items = append(items, s.docs[k])
		}
		s.mu.Unlock()
		RespondJSON(http.StatusOK, map[string]interface{}{"kind": "IngressList", "items": items})(w, r)
	}
	m.On("GET", "/endpoints/1/kubernetes/apis/networking.k8s.io/v1/ingresses", handler)
	m.On("GET", "/endpoints/1/kubernetes/apis/networking.k8s.io/v1/namespaces/default/ingresses", handler)
	m.On("GET", "/endpoints/1/kubernetes/apis/networking.k8s.io/v1/namespaces/other/ingresses", k8sEmptyItems)
}

var k8sIngressCase = k8sPartsCase{
	typ: "portainer_kubernetes_ingresses",
	setup: func(m *MockServer) {
		serveIngressList(m, fakeIngresses(m))
	},
	config: `resource "portainer_kubernetes_ingresses" "r" {
  environment_id = 1
  namespace      = "default"
  name           = "my-ingress"
  class_name     = "nginx"
  hosts          = ["app.example.com"]
}`,
	identity: map[string]knownvalue.Check{
		"environment_id": knownvalue.Int64Exact(1),
		"namespace":      knownvalue.StringExact("default"),
		"name":           knownvalue.StringExact("my-ingress"),
	},
	list: `environment_id = 1`,
	miss: `environment_id = 1
    namespace      = "other"`,
	display: "default/my-ingress",
	values: map[string]knownvalue.Check{
		"id":         knownvalue.StringExact("1:default:my-ingress"),
		"class_name": knownvalue.StringExact("nginx"),
		"hosts":      knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("app.example.com")}),
	},
}

func TestKubernetesIngress_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sIngressCase)
}

func TestKubernetesIngress_List(t *testing.T) {
	t.Parallel()
	testK8sPartsList(t, k8sIngressCase)
}

// TestKubernetesIngress_IdentityFollowsRename: a rename is an in-place
// update, and the identity follows the new ID.
func TestKubernetesIngress_IdentityFollowsRename(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	s := fakeIngresses(mock)
	s.serve(mock, "/endpoints/1/kubernetes/apis/networking.k8s.io/v1/namespaces/default/ingresses/renamed", "default/renamed")
	config := func(name string) string {
		return mockProviderConfig(mock) + fmt.Sprintf(`resource "portainer_kubernetes_ingresses" "r" {
  environment_id = 1
  namespace      = "default"
  name           = %q
}`, name)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0), skipOnOpenTofuIdentity},
		Steps: []resource.TestStep{
			{Config: config("my-ingress")},
			{
				Config: config("renamed"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("portainer_kubernetes_ingresses.r", plancheck.ResourceActionUpdate),
				}},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentity("portainer_kubernetes_ingresses.r", map[string]knownvalue.Check{
						"environment_id": knownvalue.Int64Exact(1),
						"namespace":      knownvalue.StringExact("default"),
						"name":           knownvalue.StringExact("renamed"),
					}),
				},
			},
		},
	})
}

var k8sGatewayCase = k8sPartsCase{
	typ: "portainer_kubernetes_gateway",
	setup: func(m *MockServer) {
		f := newFakeGatewayAPI(m, "gateways", gatewayDefaults)
		m.On("GET", "/kubernetes/1/gateways", func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			defer f.mu.Unlock()
			RespondJSON(http.StatusOK, append([]map[string]interface{}{}, f.objects...))(w, r)
		})
		m.On("GET", "/kubernetes/1/namespaces/other/gateways", RespondJSON(http.StatusOK, []interface{}{}))
	},
	config: strings.Replace(fmt.Sprintf(gatewayConfig, "cilium", `labels = { team = "web" }`), `"g"`, `"r"`, 1),
	identity: map[string]knownvalue.Check{
		"environment_id": knownvalue.Int64Exact(1),
		"namespace":      knownvalue.StringExact("web"),
		"name":           knownvalue.StringExact("edge"),
	},
	list: `environment_id = 1`,
	miss: `environment_id = 1
    namespace      = "other"`,
	display: "web/edge",
	values: map[string]knownvalue.Check{
		"id":         knownvalue.StringExact("1:web:edge"),
		"class_name": knownvalue.StringExact("cilium"),
		// Every label but Portainer's own, as after an import.
		"labels": knownvalue.MapExact(map[string]knownvalue.Check{"team": knownvalue.StringExact("web")}),
	},
}

func TestKubernetesGateway_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sGatewayCase)
}

func TestKubernetesGateway_List(t *testing.T) {
	t.Parallel()
	testK8sPartsList(t, k8sGatewayCase)
}

var k8sHTTPRouteCase = k8sPartsCase{
	typ: "portainer_kubernetes_gateway_http_route",
	setup: func(m *MockServer) {
		newFakeGatewayAPI(m, "gatewayhttproutes", httpRouteDefaults)
		m.On("GET", "/kubernetes/1/namespaces", RespondJSON(http.StatusOK, []map[string]interface{}{{"Name": "default"}, {"Name": "web"}}))
		m.On("GET", "/kubernetes/1/namespaces/default/gatewayhttproutes", RespondJSON(http.StatusOK, []interface{}{}))
		m.On("GET", "/kubernetes/1/namespaces/other/gatewayhttproutes", RespondJSON(http.StatusOK, []interface{}{}))
	},
	config: fmt.Sprintf(httpRouteFull, 8080),
	identity: map[string]knownvalue.Check{
		"environment_id": knownvalue.Int64Exact(1),
		"namespace":      knownvalue.StringExact("web"),
		"name":           knownvalue.StringExact("app"),
	},
	list: `environment_id = 1`,
	miss: `environment_id = 1
    namespace      = "other"`,
	display: "web/app",
	values: map[string]knownvalue.Check{
		"id":        knownvalue.StringExact("1:web:app"),
		"hostnames": knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("app.example.com")}),
	},
}

func TestKubernetesGatewayHTTPRoute_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sHTTPRouteCase)
}

func TestKubernetesGatewayHTTPRoute_List(t *testing.T) {
	t.Parallel()
	testK8sPartsList(t, k8sHTTPRouteCase)
}

var k8sPersistentVolumeCase = k8sPartsCase{
	typ: "portainer_kubernetes_persistent_volume",
	setup: func(m *MockServer) {
		s := fakePersistentVolume(m)
		m.On("GET", "/kubernetes/5/persistent_volumes", func(w http.ResponseWriter, r *http.Request) {
			out := []interface{}{}
			if v, ok := s.get("pv-data"); ok {
				pv := v.(map[string]interface{})
				pv["metadata"] = map[string]interface{}{"name": "pv-data"}
				out = append(out, pv)
			}
			RespondJSON(http.StatusOK, out)(w, r)
		})
		m.On("GET", "/kubernetes/6/persistent_volumes", RespondJSON(http.StatusOK, []interface{}{}))
	},
	config: strings.Replace(fmt.Sprintf(persistentVolumeConfig, "Retain"), `"pv"`, `"r"`, 1),
	identity: map[string]knownvalue.Check{
		"environment_id": knownvalue.Int64Exact(5),
		"name":           knownvalue.StringExact("pv-data"),
	},
	list:    `environment_id = 5`,
	miss:    `environment_id = 6`,
	display: "pv-data",
	values: map[string]knownvalue.Check{
		"id":             knownvalue.StringExact("5:pv-data"),
		"environment_id": knownvalue.Int64Exact(5),
		"name":           knownvalue.StringExact("pv-data"),
		"reclaim_policy": knownvalue.StringExact("Retain"),
		"claim_ref":      knownvalue.StringExact("web/data"),
	},
}

func TestKubernetesPersistentVolume_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sPersistentVolumeCase)
}

func TestKubernetesPersistentVolume_List(t *testing.T) {
	t.Parallel()
	testK8sPartsList(t, k8sPersistentVolumeCase)
}

var k8sScopedKubeconfigCase = k8sPartsCase{
	typ: "portainer_kubernetes_scoped_kubeconfig",
	setup: func(m *MockServer) {
		f := newFakeScopedKubeconfigs(m)
		m.On("GET", "/kubernetes/2/scoped_kubeconfig", func(w http.ResponseWriter, r *http.Request) {
			// An expired kubeconfig is not listed.
			out := []interface{}{map[string]interface{}{"id": 4, "endpointId": 2, "active": false, "createdAt": 1, "expiresAt": 2}}
			if v, ok := f.store.get("5"); ok {
				out = append(out, v)
			}
			RespondJSON(http.StatusOK, out)(w, r)
		})
		m.On("GET", "/kubernetes/3/scoped_kubeconfig", RespondJSON(http.StatusOK, []interface{}{}))
	},
	config: strings.Replace(fmt.Sprintf(scopedKubeconfigConfig, `namespaces  = ["default", "team-a"]
  description = "ci"`), `"k"`, `"r"`, 1),
	identity: map[string]knownvalue.Check{
		"environment_id":       knownvalue.Int64Exact(2),
		"scoped_kubeconfig_id": knownvalue.Int64Exact(5),
	},
	list:    `environment_id = 2`,
	miss:    `environment_id = 3`,
	display: "scoped kubeconfig 5 (ci)",
	values: map[string]knownvalue.Check{
		"id":                   knownvalue.StringExact("2:5"),
		"scoped_kubeconfig_id": knownvalue.Int64Exact(5),
		"expiry_seconds":       knownvalue.Int64Exact(3600),
		"namespaces":           knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("default"), knownvalue.StringExact("team-a")}),
		"description":          knownvalue.StringExact("ci"),
		"kubeconfig":           knownvalue.StringExact(""),
	},
}

func TestKubernetesScopedKubeconfig_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sScopedKubeconfigCase)
}

func TestKubernetesScopedKubeconfig_List(t *testing.T) {
	t.Parallel()
	testK8sPartsList(t, k8sScopedKubeconfigCase)
}

// The settings every environment or namespace has one of: identity only.

func TestKubernetesPodSecurityRule_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sPartsCase{
		typ:   "portainer_kubernetes_pod_security_rule",
		setup: func(m *MockServer) { fakePodSecurityRule(m) },
		config: `resource "portainer_kubernetes_pod_security_rule" "r" {
  endpoint_id     = 5
  host_namespaces = true
}`,
		identity: map[string]knownvalue.Check{"endpoint_id": knownvalue.Int64Exact(5)},
	})
}

func TestKubernetesIngressControllers_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sPartsCase{
		typ:      "portainer_kubernetes_ingresscontrollers",
		setup:    func(m *MockServer) { newFakeIngressControllers(m, "/kubernetes/1/ingresscontrollers") },
		config:   strings.Replace(fmt.Sprintf(ingressControllersConfig, false), `"c"`, `"r"`, 1),
		identity: map[string]knownvalue.Check{"environment_id": knownvalue.Int64Exact(1)},
		// An import takes every controller of the cluster.
		importChanges: true,
	})
}

func TestKubernetesNamespaceIngressControllers_Identity(t *testing.T) {
	t.Parallel()
	testK8sPartsIdentity(t, k8sPartsCase{
		typ:    "portainer_kubernetes_namespace_ingresscontrollers",
		setup:  func(m *MockServer) { newFakeIngressControllers(m, "/kubernetes/1/namespaces/web/ingresscontrollers") },
		config: strings.Replace(fmt.Sprintf(namespaceIngressControllersConfig, true), `"c"`, `"r"`, 1),
		identity: map[string]knownvalue.Check{
			"environment_id": knownvalue.Int64Exact(1),
			"namespace":      knownvalue.StringExact("web"),
		},
		// An import takes every controller of the namespace.
		importChanges: true,
	})
}

// TestK8sPartsIdentity: an ID is split into the identity values; an ID of
// another form gives none.
func TestK8sPartsIdentity(t *testing.T) {
	t.Parallel()
	got, ok := kubernetesGatewayIdentity.parse("1:web:edge")
	if want := map[string]any{"environment_id": int64(1), "namespace": "web", "name": "edge"}; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("parse = %v, %v; want %v", got, ok, want)
	}
	for _, id := range []string{"1:web", "x:web:edge", "1::edge", ""} {
		if got, ok := kubernetesGatewayIdentity.parse(id); ok {
			t.Errorf("parse(%q) = %v, want no identity", id, got)
		}
	}
}
