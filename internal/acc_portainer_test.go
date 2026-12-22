package internal

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// Acceptance tests of instance-wide objects (users, teams, tags, groups,
// settings, templates, registries) and of the read-only instance data
// sources. They need no environment beyond the Portainer itself.

// accAdmin returns the name and password of the administrator the API key
// belongs to (PORTAINER_ACC_ADMIN_USERNAME, default admin, and
// PORTAINER_ACC_ADMIN_PASSWORD), for the resources that sign in.
func accAdmin(t *testing.T) (string, string) {
	t.Helper()
	password := accEnv(t, "PORTAINER_ACC_ADMIN_PASSWORD", "the password of the administrator of PORTAINER_API_KEY")
	user := os.Getenv("PORTAINER_ACC_ADMIN_USERNAME")
	if user == "" {
		user = "admin"
	}
	return user, password
}

// TestAccAuth_login: e2e-tests/auth.
func TestAccAuth_login(t *testing.T) {
	user, password := accAdmin(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_auth" "login" {
  username = %q
  password = %q
}`, user, password),
			Check: accNonEmpty("portainer_auth.login", "jwt"),
		}},
	})
}

// TestAccUserAdmin_initialized: e2e-tests/user_admin. On an initialised
// instance the resource adopts the administrator (the provider has no
// credentials: the init call is public).
func TestAccUserAdmin_initialized(t *testing.T) {
	user, password := accAdmin(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
provider "portainer" {
  endpoint        = %q
  skip_ssl_verify = true
}

resource "portainer_user_admin" "init" {
  username = %q
  password = %q
}`, os.Getenv("PORTAINER_ENDPOINT"), user, password),
			Check: resource.TestCheckResourceAttr("portainer_user_admin.init", "initialized", "true"),
		}},
	})
}

// TestAccUserAPIKey_cycle: e2e-tests/user_api_key. The key is created for the
// account the provider signs in as, returned once, and revoked on destroy.
func TestAccUserAPIKey_cycle(t *testing.T) {
	user, password := accAdmin(t)
	endpoint := os.Getenv("PORTAINER_ENDPOINT")
	// The provider would read the key from the environment as well, and
	// refuses a key together with a user and password.
	t.Setenv("PORTAINER_API_KEY", "")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			// Portainer accepts POST /users/{id}/tokens only from a session:
			// the provider signs in with the password, not the API key.
			Config: fmt.Sprintf(`
provider "portainer" {
  endpoint        = %[1]q
  api_user        = %[2]q
  api_password    = %[3]q
  skip_ssl_verify = true
}

data "portainer_user" "self" {
  username = %[2]q
}

resource "portainer_user_api_key" "k" {
  user_id     = tonumber(data.portainer_user.self.id)
  description = %[4]q
  password    = %[3]q
}`, endpoint, user, password, accName("key")),
			Check: resource.ComposeTestCheckFunc(
				accNonEmpty("portainer_user_api_key.k", "raw_api_key"),
				accNonEmpty("portainer_user_api_key.k", "prefix"),
			),
		}},
	})
}

// TestAccUserTeamMembership_lookup: e2e-tests/user-team-teammembership and
// e2e-tests/data_team_memberships (a team leader reported by role).
func TestAccUserTeamMembership_lookup(t *testing.T) {
	accStart(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_user" "u" {
  username = %q
  password = "e2eStrongPassw0rd!"
  role     = 2
}

resource "portainer_user" "leader" {
  username = %q
  password = "e2eStrongPassw0rd!"
  role     = 2
}

resource "portainer_team" "t" {
  name = %q
}

resource "portainer_team_membership" "member" {
  role    = 2
  team_id = portainer_team.t.id
  user_id = portainer_user.u.id
}

resource "portainer_team_membership" "leader" {
  role    = 1
  team_id = portainer_team.t.id
  user_id = portainer_user.leader.id
}

data "portainer_user" "u" {
  username = portainer_user.u.username
}

data "portainer_team" "t" {
  name = portainer_team.t.name
}

data "portainer_team_memberships" "t" {
  team_id    = portainer_team.t.id
  depends_on = [portainer_team_membership.member, portainer_team_membership.leader]
}`, accName("user"), accName("leader"), accName("team")),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair("data.portainer_user.u", "id", "portainer_user.u", "id"),
				resource.TestCheckResourceAttrPair("data.portainer_team.t", "id", "portainer_team.t", "id"),
				resource.TestCheckResourceAttr("data.portainer_team_memberships.t", "leader_user_ids.#", "1"),
				resource.TestCheckResourceAttrPair("data.portainer_team_memberships.t", "leader_user_ids.0", "portainer_user.leader", "id"),
			),
		}},
		CheckDestroy: accGone(t, "portainer_team", func(id string, _ map[string]string) string { return "/teams/" + id }),
	})
}

// TestAccTag_lookup: e2e-tests/tag (the tag and its data source).
func TestAccTag_lookup(t *testing.T) {
	accStart(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_tag" "t" {
  name = %q
}

data "portainer_tag" "t" {
  name = portainer_tag.t.name
}`, accName("tag")),
			Check: resource.TestCheckResourceAttrPair("data.portainer_tag.t", "id", "portainer_tag.t", "id"),
		}},
	})
}

// TestAccBackup_file: e2e-tests/backup. The encrypted backup is written to
// output_path.
func TestAccBackup_file(t *testing.T) {
	accStart(t)
	out := filepath.Join(t.TempDir(), "backup.tar.gz")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_backup" "b" {
  password    = "secure-password-for-backup"
  output_path = %q
}`, out),
			Check: func(*terraform.State) error {
				st, err := os.Stat(out)
				if err != nil {
					return fmt.Errorf("no backup at %s: %w", out, err)
				}
				if st.Size() == 0 {
					return fmt.Errorf("the backup at %s is empty", out)
				}
				return nil
			},
		}},
	})
}

// TestAccSettings_e2e: e2e-tests/settings, the instance settings the e2e
// suites applied first. The values that would change how later tests run
// (password length, Edge ID enforcement, intervals) are restored afterwards.
func TestAccSettings_e2e(t *testing.T) {
	accStart(t)
	before := accAPI(t, http.MethodGet, "/settings", nil)
	t.Cleanup(func() {
		restore := map[string]interface{}{}
		for _, k := range []string{"LogoURL", "SnapshotInterval", "UserSessionTimeout", "EnforceEdgeID", "InternalAuthSettings"} {
			if v := accJSON(before, k); v != nil {
				restore[k] = v
			}
		}
		accAPI(t, http.MethodPut, "/settings", restore)
	})
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_settings" "s" {
  authentication_method        = 1
  logo_url                     = "https://www.portainer.io/hubfs/portainer-logo-black.svg"
  snapshot_interval            = "15m"
  user_session_timeout         = "8h"
  enable_edge_compute_features = true
  enforce_edge_id              = true

  internal_auth_settings {
    required_password_length = 18
  }

  ldap_settings {
    anonymous_mode    = true
    auto_create_users = true
    password          = "readonly"
    reader_dn         = "cn=readonly-account,dc=example,dc=com"
    start_tls         = true
    url               = "ldap.example.com:389"
  }
}`),
			Check: func(*terraform.State) error {
				s := accAPI(t, http.MethodGet, "/settings", nil)
				if got := accJSONString(accJSON(s, "InternalAuthSettings", "RequiredPasswordLength")); got != "18" {
					return fmt.Errorf("RequiredPasswordLength is %s", got)
				}
				if got := accJSONString(accJSON(s, "SnapshotInterval")); got != "15m" {
					return fmt.Errorf("SnapshotInterval is %s", got)
				}
				return nil
			},
		}},
	})
}

// TestAccInstanceReadOnlyDataSources: e2e-tests/data_portainer_readonly,
// e2e-tests/data_connection_checks and e2e-tests/data_templates_catalogue.
func TestAccInstanceReadOnlyDataSources(t *testing.T) {
	accStart(t)
	// /endpoints/summary and /users/{id}/effective-access.
	accRequireVersion(t, "2.45.0", "the environment summary and the effective access of a user")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accProvider() + `
data "portainer_system" "this" {}
data "portainer_settings_public" "this" {}
data "portainer_motd" "this" {}
data "portainer_endpoints_summary" "fleet" {}
data "portainer_user_access" "me" {}

# CI has neither a registry nor an LDAP server: both checks report failure,
# which they have to do without failing the plan. The registry credentials
# are required by Portainer but never used (the host does not resolve).
data "portainer_registry_connection" "unreachable" {
  url           = "registry.invalid.example"
  type          = 3
  username      = "unused"
  password      = "unused"
  fail_on_error = false
}

data "portainer_ldap_check" "unreachable" {
  url           = "ldap.invalid.example:389"
  fail_on_error = false
}

# Portainer fetches both from the internet.
data "portainer_app_templates" "catalogue" {}

data "portainer_helm_chart" "repo_index" {
  repo = "https://charts.bitnami.com/bitnami"
}`,
			Check: resource.ComposeTestCheckFunc(
				accNonEmpty("data.portainer_system.this", "server_version"),
				resource.TestCheckResourceAttr("data.portainer_system.this", "admin_initialized", "true"),
				resource.TestCheckResourceAttrSet("data.portainer_settings_public.this", "enable_edge_compute_features"),
				accPositive("data.portainer_endpoints_summary.fleet", "total"),
				accNonEmpty("data.portainer_user_access.me", "username"),
				resource.TestCheckResourceAttr("data.portainer_registry_connection.unreachable", "success", "false"),
				resource.TestCheckResourceAttr("data.portainer_ldap_check.unreachable", "success", "false"),
				resource.TestCheckResourceAttrSet("data.portainer_app_templates.catalogue", "templates.#"),
				accNonEmpty("data.portainer_helm_chart.repo_index", "content"),
			),
		}},
	})
}

// TestAccCustomTemplate_string: e2e-tests/custom_template_string.
func TestAccCustomTemplate_string(t *testing.T) {
	accStart(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_custom_template" "t" {
  title             = %q
  description       = "Deploy Portainer Agent container"
  note              = "Runs Portainer Agent container with required mounts"
  platform          = 1
  type              = 2
  edge_template     = false
  is_compose_format = false
  file_content      = <<-EOT
    version: "3"
    services:
      agent:
        image: portainer/agent
        container_name: portainer_agent
        ports:
          - "9001:9001"
        volumes:
          - /var/run/docker.sock:/var/run/docker.sock
          - /var/lib/docker/volumes:/var/lib/docker/volumes
          - /:/host
        restart: always
  EOT
}`, accName("template-string")),
			Check: resource.TestCheckResourceAttrSet("portainer_custom_template.t", "id"),
		}},
		CheckDestroy: accGone(t, "portainer_custom_template", func(id string, _ map[string]string) string { return "/custom_templates/" + id }),
	})
}

// TestAccCustomTemplate_fileRoundTrip: e2e-tests/custom_template_file, the
// stored stack file read back through portainer_custom_template_file.
func TestAccCustomTemplate_fileRoundTrip(t *testing.T) {
	accStart(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_custom_template" "t" {
  title        = %q
  description  = "e2e"
  note         = "created by the acceptance tests"
  platform     = 1
  type         = 2
  file_content = "version: '3'\nservices:\n  web:\n    image: nginx:alpine\n"
}

data "portainer_custom_template_file" "t" {
  template_id = portainer_custom_template.t.id
}`, accName("template-file")),
			Check: resource.TestCheckResourceAttrWith("data.portainer_custom_template_file.t", "file_content", func(v string) error {
				if v == "" {
					return fmt.Errorf("the stored template file must be readable back")
				}
				return nil
			}),
		}},
	})
}

// TestAccCustomTemplate_repository: e2e-tests/custom_template_repository.
func TestAccCustomTemplate_repository(t *testing.T) {
	accStart(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_custom_template" "t" {
  title                = %q
  description          = "Deploy Portainer Agent container"
  note                 = "Runs Portainer Agent container with required mounts"
  platform             = 1
  type                 = 2
  repository_url       = "https://github.com/docker/awesome-compose"
  repository_reference = "refs/heads/master"
  compose_file_path    = "gitea-postgres/compose.yaml"
}`, accName("template-repo")),
			Check: resource.TestCheckResourceAttrSet("portainer_custom_template.t", "id"),
		}},
	})
}

// TestAccCustomTemplate_fromSource: e2e-tests/custom_template_source. A
// template built from a Portainer Source (2.43+) converges with the .git
// suffix of the Source URL, and every update names the Source again. The
// repository is one no other test deploys: Portainer 3.x creates a Source of
// its own for every Git stack, and refuses a second Source with the same URL
// and credentials (409).
func TestAccCustomTemplate_fromSource(t *testing.T) {
	accStart(t)
	accRequireVersion(t, "2.43.0", "custom templates from a Portainer Source")
	config := func(description string) string {
		return accConfig(`
resource "portainer_gitops_source" "s" {
  name     = %q
  url      = "https://github.com/dockersamples/example-voting-app.git"
  interval = "1h"
  public   = true
}

resource "portainer_custom_template" "t" {
  title             = %q
  description       = %q
  note              = "e2e"
  platform          = 1
  type              = 2
  source_id         = portainer_gitops_source.s.id
  compose_file_path = "docker-compose.yml"
}`, accName("source"), accName("template-source"), description)
	}
	var id string
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				Config: config("Custom template created from a Portainer Source"),
				Check: resource.ComposeTestCheckFunc(
					accCapture("portainer_custom_template.t", "id", &id),
					func(*terraform.State) error {
						if u := accJSON(accAPI(t, http.MethodGet, "/custom_templates/"+id, nil), "GitConfig", "URL"); u == nil || u == "" {
							return fmt.Errorf("the template has no Git configuration: it was not built from the Source")
						}
						return nil
					},
				),
			},
			{Config: config("Custom template created from a Portainer Source, updated")},
		},
	})
}

// TestAccRegistry_allTypes: e2e-tests/registry. One registry of every type,
// the data source lookup, and team access to a registry on an environment.
func TestAccRegistry_allTypes(t *testing.T) {
	accStart(t)
	p := accName("reg")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_registry" "quay" {
  name                   = "%[1]s-quay"
  url                    = "quay.io"
  type                   = 1
  authentication         = true
  username               = "quay-user"
  password               = "quay-token"
  quay_use_organisation  = true
  quay_organisation_name = "myorg"
}

resource "portainer_registry" "azure" {
  name     = "%[1]s-azure"
  url      = "myproject.azurecr.io"
  type     = 2
  username = "azure-user"
  password = "azure-password"
}

resource "portainer_registry" "custom" {
  name           = "%[1]s-custom"
  url            = "%[1]s.example.com"
  type           = 3
  authentication = false
}

resource "portainer_registry" "custom_auth" {
  name           = "%[1]s-custom-auth"
  url            = "%[1]s.example.com"
  type           = 3
  authentication = true
  username       = "custom-registry-user"
  password       = "custom-registry-password"
}

resource "portainer_registry" "github_custom" {
  name           = "%[1]s-github"
  url            = "ghcr.io"
  type           = 3
  authentication = true
  username       = "your-github-username"
  password       = "your-github-access-token"
}

resource "portainer_registry" "gitlab" {
  name         = "%[1]s-gitlab"
  url          = "registry.gitlab.com"
  type         = 4
  username     = "gitlab-user"
  password     = "gitlab-access-token"
  instance_url = "https://gitlab.com"
}

resource "portainer_registry" "proget" {
  name     = "%[1]s-proget"
  url      = "proget.example.com/example-registry"
  base_url = "proget.example.com"
  type     = 5
  username = "proget-user"
  password = "proget-password"
}

resource "portainer_registry" "dockerhub" {
  name     = "%[1]s-dockerhub"
  type     = 6
  url      = "docker.io"
  username = "docker-user"
  password = "docker-access-token"
}

resource "portainer_registry" "ecr_anonymous" {
  name           = "%[1]s-ecr-anonymous"
  url            = "123456789.dkr.ecr.us-east-1.amazonaws.com"
  type           = 7
  authentication = false
}

resource "portainer_registry" "ecr" {
  name           = "%[1]s-ecr"
  url            = "123456789.dkr.ecr.us-east-1.amazonaws.com"
  type           = 7
  authentication = true
  username       = "aws-access-key"
  password       = "aws-secret-key"
  aws_region     = "us-east-1"
}

data "portainer_registry" "custom" {
  name = portainer_registry.custom.name
}

resource "portainer_team" "t" {
  name = "%[1]s-team"
}

resource "portainer_environment" "e" {
  name                = "%[1]s-env"
  environment_address = "unix:///var/run/docker.sock"
  public_ip           = "unix:///var/run/docker.sock"
  type                = 1
  team_access_policies = {
    (portainer_team.t.id) = 2
  }
}

# Name and URL differ from the custom registry above: Portainer refuses a
# second registry with the same name, or with the same URL and credentials.
resource "portainer_registry" "access" {
  name           = "%[1]s-access"
  url            = "access.%[1]s.example.com"
  type           = 3
  authentication = false
}

resource "portainer_registry_access" "a" {
  registry_id = portainer_registry.access.id
  endpoint_id = portainer_environment.e.id
  team_id     = portainer_team.t.id
}`, p),
			Check: resource.TestCheckResourceAttrPair("data.portainer_registry.custom", "id", "portainer_registry.custom", "id"),
		}},
		CheckDestroy: accGone(t, "portainer_registry", func(id string, _ map[string]string) string { return "/registries/" + id }),
	})
}

// TestAccRegistry_passwordWriteOnly: e2e-tests/registry_password_wo. The
// write-only password stays out of state, at creation and after a rotation
// (write-only attributes need Terraform or OpenTofu 1.11).
func TestAccRegistry_passwordWriteOnly(t *testing.T) {
	accStart(t)
	name := accName("registry-wo")
	config := func(password string, ver int) string {
		return accConfig(`
resource "portainer_registry" "wo" {
  name                = %q
  url                 = "%s.example.com"
  type                = 3
  authentication      = true
  username            = "e2e-bot"
  password_wo         = %q
  password_wo_version = %d
}`, name, name, password, ver)
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		Steps: []resource.TestStep{
			{Config: config("e2e-first-secret", 1), Check: accNotInState("e2e-first-secret")},
			{Config: config("e2e-second-secret", 2), Check: accNotInState("e2e-second-secret")},
		},
	})
}

// TestAccSSL_certificate: e2e-tests/ssl. It replaces the certificate of the
// server, so it runs only where that is wanted (ACC_SSL=1, a job of its own).
func TestAccSSL_certificate(t *testing.T) {
	accEnv(t, "ACC_SSL", "1 to let the test replace the server certificate")
	cert, err := filepath.Abs("testdata/acc/ssl/server.crt")
	if err != nil {
		t.Fatal(err)
	}
	key, _ := filepath.Abs("testdata/acc/ssl/server.key")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_ssl" "s" {
  cert         = file(%q)
  key          = file(%q)
  http_enabled = false
}`, cert, key),
		}},
	})
}

// TestAccUserAdmin_setupToken: e2e-tests/user_admin_setup_token. Portainer
// 2.45+ initialises a fresh instance only with the X-Setup-Token of its log,
// and answers the init call with 403 on an initialised instance until it
// restarts. The resource has to converge after the bootstrap, and adopt the
// initialised instance without the token. ACC_FRESH_PORTAINER_URL names an
// uninitialised instance and ACC_FRESH_PORTAINER_SETUP_TOKEN its token
// (acc-env.sh with ACC_FRESH_PORTAINER=1 starts one).
func TestAccUserAdmin_setupToken(t *testing.T) {
	endpoint := accEnv(t, "ACC_FRESH_PORTAINER_URL", "an uninitialised Portainer")
	token := accEnv(t, "ACC_FRESH_PORTAINER_SETUP_TOKEN", "the setup token of ACC_FRESH_PORTAINER_URL")
	config := func(token string) string {
		return fmt.Sprintf(`
provider "portainer" {
  endpoint        = %q
  skip_ssl_verify = true
}

resource "portainer_user_admin" "bootstrap" {
  username    = "admin"
  password    = "e2e-Bootstrap-Admin-123"
  setup_token = %q
}`, endpoint, token)
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: config(token), Check: resource.TestCheckResourceAttr("portainer_user_admin.bootstrap", "initialized", "true")},
			{Config: config(token), PlanOnly: true},
		},
	})
	// A new state: the instance is initialised, and Portainer still enforces
	// the token it no longer accepts; the resource must not call init.
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps:                    []resource.TestStep{{Config: config("")}},
	})
}
