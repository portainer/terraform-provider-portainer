package internal

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// moreIdentityCase is a resource of fw_list_identity_more.go /
// fw_list_resources_more.go, run against its fake API.
type moreIdentityCase struct {
	typ, name string // resource type and the name of its block
	// setup registers the fake API and returns the resource block.
	setup func(t *testing.T, m *MockServer) string
	// identity is checked on the created object and on the filtered result.
	identity map[string]knownvalue.Check
	// importChanges: the configuration sets values Portainer never returns,
	// so the plan after an import is not empty (as after an import by ID).
	importChanges bool

	// display is the display name of the created object in a query, values
	// are checked on its listed resource (include_resource).
	display string
	values  map[string]knownvalue.Check
	// all is the list configuration listing everything ("" for none),
	// filter one that matches only the object, miss one that matches nothing.
	all, filter, miss string
}

func idIdentity(id string) map[string]knownvalue.Check {
	return map[string]knownvalue.Check{"id": knownvalue.StringExact(id)}
}

// testMoreIdentity: the identity is stored on create and the resource imports
// by identity (an import block with `identity`), planning what an import by
// ID plans.
func testMoreIdentity(t *testing.T, c moreIdentityCase) {
	t.Helper()
	mock := NewMockServer(t)
	config := mockProviderConfig(mock) + c.setup(t, mock)
	addr := c.typ + "." + c.name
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
		},
	})
}

// testMoreList: `terraform query` lists the created object with its identity
// and, with include_resource, the state an import reads; the filters narrow
// the list.
func testMoreList(t *testing.T, c moreIdentityCase) {
	t.Helper()
	mock := NewMockServer(t)
	config := mockProviderConfig(mock) + c.setup(t, mock)
	byName := queryfilter.ByDisplayName(knownvalue.StringExact(c.display))
	values := make([]querycheck.KnownValueCheck, 0, len(c.values))
	for k, v := range c.values {
		values = append(values, querycheck.KnownValueCheck{Path: tfjsonpath.New(k), KnownValue: v})
	}
	query := dkListConfig(c.typ, "all", c.all, true) + dkListConfig(c.typ, "match", c.filter, false) + dkListConfig(c.typ, "miss", c.miss, false)
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0), skipOnOpenTofuList},
		Steps: []resource.TestStep{
			{Config: config},
			{
				Query:  true,
				Config: query,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLengthAtLeast(c.typ+".all", 1),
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

// ---------------------------------------------------------------------------
// Resources with the { id } identity and a list resource
// ---------------------------------------------------------------------------

var moreCloudCredentialsCase = moreIdentityCase{
	typ: "portainer_cloud_credentials", name: "c",
	setup: func(_ *testing.T, m *MockServer) string {
		f := &fakeCloudCredentials{}
		f.register(m)
		m.On("GET", "/cloud/credentials", func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			defer f.mu.Unlock()
			list := []map[string]interface{}{{"id": 5, "name": "other", "provider": "gcp"}}
			if f.cred != nil {
				list = append(list, map[string]interface{}{"id": 18, "name": f.cred["name"], "provider": f.cred["provider"]})
			}
			RespondJSON(http.StatusOK, list)(w, r)
		})
		return cloudCredentialsConfig("aws-prod", "AKIA")
	},
	identity: idIdentity("18"),
	display:  "aws-prod",
	values:   map[string]knownvalue.Check{"name": knownvalue.StringExact("aws-prod"), "cloud_provider": knownvalue.StringExact("aws")},
	filter: `name           = "aws-prod"
    cloud_provider = "aws"`,
	miss: `cloud_provider = "digitalocean"`,
}

func TestCloudCredentialsResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreCloudCredentialsCase)
}

func TestCloudCredentialsResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreCloudCredentialsCase)
}

var morePolicyCase = moreIdentityCase{
	typ: "portainer_policy", name: "p",
	setup: func(_ *testing.T, m *MockServer) string {
		f := newFakePolicies(m, 2)
		m.On("GET", "/policies", func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			defer f.mu.Unlock()
			list := []map[string]interface{}{}
			for id := 1; id <= f.nextID; id++ {
				if p, ok := f.policies[id]; ok {
					list = append(list, map[string]interface{}{"Id": id, "Name": p["Name"], "Type": p["Type"]})
				}
			}
			RespondJSON(http.StatusOK, map[string]interface{}{"policies": list})(w, r)
		})
		return fmt.Sprintf(policyFullConfig, "rbac")
	},
	identity: idIdentity("1"),
	// allow_override is not read back, as with an import by ID.
	importChanges: true,
	display:       "rbac",
	values:        map[string]knownvalue.Check{"name": knownvalue.StringExact("rbac"), "policy_type": knownvalue.StringExact("rbac-k8s"), "allow_override": knownvalue.Bool(false)},
	filter: `name        = "rbac"
    policy_type = "rbac-k8s"`,
	miss: `policy_type = "setup-k8s"`,
}

func TestPolicyResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, morePolicyCase)
}

func TestPolicyResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, morePolicyCase)
}

var moreAlertingRuleCase = moreIdentityCase{
	typ: "portainer_alerting_rule", name: "r",
	setup: func(_ *testing.T, m *MockServer) string {
		other := predefinedAlertingRule(43)
		other["name"], other["category"] = "Low disk", "storage"
		newFakeAlertingRules(predefinedAlertingRule(42), other).register(m)
		return `
resource "portainer_alerting_rule" "r" {
  rule_id   = 42
  enabled   = true
  severity  = "critical"
  threshold = 90
}`
	},
	identity: idIdentity("42"),
	display:  "High CPU",
	values: map[string]knownvalue.Check{
		"rule_id": knownvalue.Int64Exact(42), "name": knownvalue.StringExact("High CPU"),
		"severity": knownvalue.StringExact("critical"), "created": knownvalue.Bool(false),
	},
	filter: `name     = "High CPU"
    category = "environment"`,
	miss: `name = "Nothing"`,
}

func TestAlertingRuleResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreAlertingRuleCase)
}

func TestAlertingRuleResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreAlertingRuleCase)
}

var moreAddonCase = moreIdentityCase{
	typ: "portainer_addon", name: "a",
	setup: func(_ *testing.T, m *MockServer) string {
		f := newFakeAddonAPI(m)
		m.On("GET", "/addons", func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			defer f.mu.Unlock()
			// An add-on of the catalog that was never installed is not listed.
			list := []map[string]interface{}{f.inspect(), {"id": "other", "displayName": "Other", "lifecycleStatus": ""}}
			RespondJSON(http.StatusOK, map[string]interface{}{"addons": list})(w, r)
		})
		return addonMinimalConfig
	},
	identity: idIdentity("portal-template"),
	display:  "Portal",
	values: map[string]knownvalue.Check{
		"addon_id": knownvalue.StringExact("portal-template"), "lifecycle_status": knownvalue.StringExact("installed"),
		"force_uninstall": knownvalue.Bool(false), "prune_config_on_uninstall": knownvalue.Bool(false),
	},
	filter: `display_name = "Portal"`,
	miss:   `display_name = "Other"`,
}

func TestAddonResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreAddonCase)
}

func TestAddonResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreAddonCase)
}

var moreD2KEnvironmentCase = moreIdentityCase{
	typ: "portainer_d2k_environment", name: "d",
	setup: func(_ *testing.T, m *MockServer) string {
		f := newFakeD2K(m, 12)
		m.On("GET", "/endpoints", func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			defer f.mu.Unlock()
			list := []map[string]interface{}{{"Id": 1, "Name": "local", "GroupId": 1, "TagIds": []int{}}}
			for id := 12; id <= f.nextID; id++ {
				if env, ok := f.envs[id]; ok {
					list = append(list, env)
				}
			}
			RespondJSON(http.StatusOK, list)(w, r)
		})
		return `resource "portainer_d2k_environment" "d" {
  parent_environment_id = 3
  name                  = "team-a"
}`
	},
	identity: idIdentity("12"),
	display:  "team-a",
	values: map[string]knownvalue.Check{
		"name": knownvalue.StringExact("team-a"), "namespace": knownvalue.StringExact("d2k-team-a"),
		"parent_environment_id": knownvalue.Int64Exact(3), "environment_id": knownvalue.Int64Exact(12),
	},
	filter: `environment_name      = "team-a"
    parent_environment_id = 3`,
	miss: `parent_environment_id = 4`,
}

func TestD2KEnvironmentResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreD2KEnvironmentCase)
}

func TestD2KEnvironmentResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreD2KEnvironmentCase)
}

var moreEdgeUpdateSchedulesCase = moreIdentityCase{
	typ: "portainer_edge_update_schedules", name: "s",
	setup: func(_ *testing.T, m *MockServer) string {
		f := newFakeEdgeUpdateSchedules(m, 1)
		m.On("GET", "/edge_update_schedules", func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			defer f.mu.Unlock()
			list := []map[string]interface{}{}
			for id := 1; id <= f.nextID; id++ {
				if s, ok := f.schedules[id]; ok {
					list = append(list, s)
				}
			}
			RespondJSON(http.StatusOK, list)(w, r)
		})
		return edgeUpdateScheduleHCL("portainer/agent:2.0", "[1]")
	},
	identity: idIdentity("1"),
	display:  "fleet-update",
	values:   map[string]knownvalue.Check{"name": knownvalue.StringExact("fleet-update"), "agent_image": knownvalue.StringExact("portainer/agent:2.0")},
	filter:   `name = "fleet-update"`,
	miss:     `name = "other"`,
}

func TestEdgeUpdateSchedulesResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreEdgeUpdateSchedulesCase)
}

func TestEdgeUpdateSchedulesResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreEdgeUpdateSchedulesCase)
}

var moreKubeSoloOfflineBundleCase = moreIdentityCase{
	typ: "portainer_kubesolo_offline_bundle", name: "b",
	setup: func(t *testing.T, m *MockServer) string {
		newFakeKubeSoloBundles(m, testKubeSoloBundleName)
		return kubeSoloBundleHCL(writeTestBundle(t, "abc"))
	},
	identity: idIdentity(testKubeSoloBundleName),
	// file_sha256 is not read back, as with an import by ID.
	importChanges: true,
	display:       testKubeSoloBundleName,
	values:        map[string]knownvalue.Check{"name": knownvalue.StringExact(testKubeSoloBundleName), "arch": knownvalue.StringExact("amd64"), "size": knownvalue.Int64Exact(3)},
	filter: `arch = "amd64"
    libc = "glibc"`,
	miss: `arch = "riscv64"`,
}

func TestKubeSoloOfflineBundleResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreKubeSoloOfflineBundleCase)
}

func TestKubeSoloOfflineBundleResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreKubeSoloOfflineBundleCase)
}

var moreSharedGitCredentialCase = moreIdentityCase{
	typ: "portainer_shared_git_credential", name: "g",
	setup: func(_ *testing.T, m *MockServer) string {
		newFakeGitCredentials(m, "/cloud/gitcredentials", 0, 3)
		return `
resource "portainer_shared_git_credential" "g" {
  name               = "github"
  username           = "robot"
  password           = "token"
  authorization_type = 1
}`
	},
	identity: idIdentity("1"),
	// The password is never read back, as with an import by ID.
	importChanges: true,
	display:       "github",
	values:        map[string]knownvalue.Check{"name": knownvalue.StringExact("github"), "username": knownvalue.StringExact("robot"), "password": knownvalue.Null()},
	filter:        `name = "github"`,
	miss:          `name = "gitlab"`,
}

func TestSharedGitCredentialResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreSharedGitCredentialCase)
}

func TestSharedGitCredentialResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreSharedGitCredentialCase)
}

// TestSharedGitCredentialResource_ListAdoptsURLPattern: a listed credential
// carries its url_pattern, as the first read after an import adopts it.
func TestSharedGitCredentialResource_ListAdoptsURLPattern(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	mock.On("GET", "/cloud/gitcredentials", RespondJSON(http.StatusOK, []map[string]interface{}{{"id": 4, "name": "org", "username": "bot", "authorizationType": 0}}))
	mock.On("GET", "/cloud/gitcredentials/4", RespondJSON(http.StatusOK, map[string]interface{}{"id": 4, "name": "org", "username": "bot", "authorizationType": 0, "urlPattern": "github.com/org/*"}))
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0), skipOnOpenTofuList},
		Steps: []resource.TestStep{
			{Config: mockProviderConfig(mock)},
			{
				Query:  true,
				Config: dkListConfig("portainer_shared_git_credential", "all", "", true),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("portainer_shared_git_credential.all", 1),
					querycheck.ExpectResourceKnownValues("portainer_shared_git_credential.all", queryfilter.ByDisplayName(knownvalue.StringExact("org")), []querycheck.KnownValueCheck{
						{Path: tfjsonpath.New("url_pattern"), KnownValue: knownvalue.StringExact("github.com/org/*")},
					}),
				},
			},
		},
	})
}

var moreTeamMembershipCase = moreIdentityCase{
	typ: "portainer_team_membership", name: "m",
	setup: func(_ *testing.T, m *MockServer) string {
		f := newFakeUsersAPI(m)
		user := f.addUser("alice", "pw", 2)
		team := f.addTeam("ops")
		return fmt.Sprintf(`resource "portainer_team_membership" "m" {
  team_id = %d
  user_id = %d
  role    = 2
}`, team, user)
	},
	identity: idIdentity("3"),
	display:  "team 2, user 1",
	values:   map[string]knownvalue.Check{"team_id": knownvalue.Int64Exact(2), "user_id": knownvalue.Int64Exact(1), "role": knownvalue.Int64Exact(2)},
	filter: `team_id = 2
    user_id = 1`,
	miss: `team_id = 9`,
}

func TestTeamMembershipResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreTeamMembershipCase)
}

func TestTeamMembershipResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreTeamMembershipCase)
}

// ---------------------------------------------------------------------------
// Resources with a composite identity
// ---------------------------------------------------------------------------

var moreHelmUserRepositoryCase = moreIdentityCase{
	typ: "portainer_helm_user_repository", name: "r",
	setup: func(_ *testing.T, m *MockServer) string {
		newFakeHelmUserRepos(m, 7, 11)
		return `
resource "portainer_helm_user_repository" "r" {
  user_id = 7
  url     = "https://charts.example.com"
}`
	},
	identity: map[string]knownvalue.Check{"user_id": knownvalue.Int64Exact(7), "id": knownvalue.StringExact("11")},
	display:  "https://charts.example.com",
	values:   map[string]knownvalue.Check{"id": knownvalue.StringExact("11"), "user_id": knownvalue.Int64Exact(7), "url": knownvalue.StringExact("https://charts.example.com")},
	all:      `user_id = 7`,
	filter: `user_id = 7
    url     = "https://charts.example.com"`,
	miss: `user_id = 7
    url     = "https://other.example.com"`,
}

func TestHelmUserRepositoryResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreHelmUserRepositoryCase)
}

func TestHelmUserRepositoryResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreHelmUserRepositoryCase)
}

// TestHelmUserRepositoryResource_ImportUserAndID: "<user_id>:<id>" imports
// the repository with its user, which the repository ID alone cannot.
func TestHelmUserRepositoryResource_ImportUserAndID(t *testing.T) {
	t.Parallel()
	mock := NewMockServer(t)
	newFakeHelmUserRepos(mock, 7, 11)
	config := mockProviderConfig(mock) + `
resource "portainer_helm_user_repository" "r" {
  user_id = 7
  url     = "https://charts.example.com"
}`
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				Config:            config,
				ResourceName:      "portainer_helm_user_repository.r",
				ImportState:       true,
				ImportStateId:     "7:11",
				ImportStateVerify: true,
			},
		},
	})
}

var moreEndpointGroupAccessCase = moreIdentityCase{
	typ: "portainer_endpoint_group_access", name: "a",
	setup: func(_ *testing.T, m *MockServer) string {
		f := newFakeEndpointGroups(m)
		f.seed(4, "prod")
		f.seed(5, "dev")
		return `resource "portainer_endpoint_group_access" "a" {
  endpoint_group_id = 4
  team_id           = 11
  role_id           = 3
}`
	},
	identity: map[string]knownvalue.Check{
		"endpoint_group_id": knownvalue.Int64Exact(4), "principal_type": knownvalue.StringExact("team"), "principal_id": knownvalue.Int64Exact(11),
	},
	display: "prod: team 11",
	values: map[string]knownvalue.Check{
		"id": knownvalue.StringExact("4:team:11"), "endpoint_group_id": knownvalue.Int64Exact(4),
		"team_id": knownvalue.Int64Exact(11), "user_id": knownvalue.Null(), "role_id": knownvalue.Int64Exact(3),
	},
	filter: `endpoint_group_id = 4`,
	miss:   `endpoint_group_id = 5`,
}

func TestEndpointGroupAccessResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreEndpointGroupAccessCase)
}

func TestEndpointGroupAccessResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreEndpointGroupAccessCase)
}

var moreRegistryAccessCase = moreIdentityCase{
	typ: "portainer_registry_access", name: "a",
	setup: func(_ *testing.T, m *MockServer) string {
		f := newFakeRegistries(m)
		f.add(&portainerRegistry{ID: 1, Name: "hub", Type: 6, RegistryAccesses: map[string]registryAccessPolicies{}})
		return `
resource "portainer_registry_access" "a" {
  registry_id = 1
  endpoint_id = 2
  team_id     = 7
  role_id     = 2
}`
	},
	identity: map[string]knownvalue.Check{
		"registry_id": knownvalue.Int64Exact(1), "endpoint_id": knownvalue.Int64Exact(2),
		"principal_type": knownvalue.StringExact("team"), "principal_id": knownvalue.Int64Exact(7),
	},
	display: "hub on environment 2: team 7",
	values: map[string]knownvalue.Check{
		"id": knownvalue.StringExact("1:2:team:7"), "team_id": knownvalue.Int64Exact(7),
		"user_id": knownvalue.Null(), "role_id": knownvalue.Int64Exact(2),
	},
	filter: `registry_id = 1
    endpoint_id = 2`,
	miss: `endpoint_id = 3`,
}

func TestRegistryAccessResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreRegistryAccessCase)
}

func TestRegistryAccessResource_List(t *testing.T) {
	t.Parallel()
	testMoreList(t, moreRegistryAccessCase)
}

func TestOmniClusterResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreIdentityCase{
		typ: "portainer_omni_cluster", name: "c",
		setup: func(_ *testing.T, m *MockServer) string {
			(&fakeOmniCluster{}).register(m, "3", "edge-fleet")
			return omniClusterHCL("true")
		},
		identity: map[string]knownvalue.Check{"credential_id": knownvalue.Int64Exact(3), "name": knownvalue.StringExact("edge-fleet")},
		// validate_before_create and the machine blocks are not read back, as
		// with an import by ID.
		importChanges: true,
	})
}

// ---------------------------------------------------------------------------
// Resources with an identity but no list resource: one object per add-on or
// alert rule (the add-on and alert rule lists give their IDs), or no
// endpoint to list them (silences).
// ---------------------------------------------------------------------------

func TestAddonAccessResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreIdentityCase{
		typ: "portainer_addon_access", name: "a",
		setup: func(_ *testing.T, m *MockServer) string {
			newFakeAddonAPI(m)
			return addonAccessFullConfig
		},
		identity: idIdentity("portal-template"),
	})
}

func TestAddonConfigResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreIdentityCase{
		typ: "portainer_addon_config", name: "c",
		setup: func(_ *testing.T, m *MockServer) string {
			newFakeAddonAPI(m)
			return `
resource "portainer_addon_config" "c" {
  addon_id = "portal-template"
  entry {
    key   = "BASE_DOMAIN"
    value = "example.com"
  }
}`
		},
		identity: idIdentity("portal-template"),
	})
}

func TestAlertingRuleGroupsResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreIdentityCase{
		typ: "portainer_alerting_rule_groups", name: "g",
		setup: func(_ *testing.T, m *MockServer) string {
			newFakeAlertingRules(map[string]interface{}{"id": 7, "name": "High CPU", "isInternal": true}).register(m)
			return `
resource "portainer_alerting_rule_groups" "g" {
  rule_id            = 7
  endpoint_group_ids = [2, 5]
}`
		},
		identity: idIdentity("7"),
	})
}

func TestAlertingRuleTiersResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreIdentityCase{
		typ: "portainer_alerting_rule_tiers", name: "t",
		setup: func(_ *testing.T, m *MockServer) string {
			newFakeAlertingRules(map[string]interface{}{"id": 7, "description": "CPU saturation", "enabled": false}).register(m)
			return `
resource "portainer_alerting_rule_tiers" "t" {
  rule_id            = 7
  condition_operator = ">"
  duration           = 5
  tier {
    severity  = "warning"
    threshold = 80
  }
}`
		},
		identity: idIdentity("7"),
	})
}

func TestAlertingSilenceResource_Identity(t *testing.T) {
	t.Parallel()
	testMoreIdentity(t, moreIdentityCase{
		typ: "portainer_alerting_silence", name: "s",
		setup: func(_ *testing.T, m *MockServer) string {
			m.On("POST", "/observability/alerting/silence", RespondJSON(http.StatusOK, map[string]interface{}{"silenceID": "abc-123"}))
			m.On("GET", "/observability/alerting/alerts", RespondJSON(http.StatusOK, []map[string]interface{}{}))
			m.On("DELETE", "/observability/alerting/silence/abc-123", RespondString(http.StatusNoContent, "", ""))
			return alertingSilenceConfig
		},
		identity: idIdentity("abc-123"),
		// Portainer cannot read a silence back, so an import (by ID or by
		// identity) knows only its ID and plans to replace it.
		importChanges: true,
	})
}
