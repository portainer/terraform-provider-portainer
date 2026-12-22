package internal

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Shared helpers of the acceptance tests in acc_*_test.go, which replaced the
// bash suites of e2e-tests/ (see e2e-tests/MIGRATION.md). What a test runs
// against is named by environment variables that e2e-tests/lib/acc-env.sh
// sets; a test skips itself when its tier is not there:
//
//	PORTAINER_ACC_DOCKER_ENV_ID   local Docker environment (CE docker tier)
//	PORTAINER_ACC_SWARM_ENV_ID    the same environment, once the host is a Swarm manager
//	PORTAINER_ACC_SWARM_SERVICE   a Swarm service on it
//	PORTAINER_ACC_CONTAINER       a running container on it
//	PORTAINER_ACC_K8S_ENV_ID      a Kubernetes environment (k3d)
//	ACC_K8S_AGENT_ADDRESS         tcp://host:9001 of the Portainer agent in k3d
//	ACC_FRESH_PORTAINER_URL       an uninitialised Portainer and its setup token
//	ACC_FRESH_PORTAINER_SETUP_TOKEN
//	ACC_SSL=1                     portainer_ssl may replace the server certificate
//	PORTAINER_ACC_BE=1            Business Edition (licensed)
//	PORTAINER_ACC_BE_LICENSE      a Business Edition license key (portainer_licenses)

// accStart skips an acceptance test unless TF_ACC is set and a Portainer is
// named. Call it first: the helpers below talk to the server.
func accStart(t *testing.T) {
	t.Helper()
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skipf("acceptance tests need %s=1", resource.EnvTfAcc)
	}
	accPreCheck(t)
}

// accEnv returns the value of an environment variable naming part of the test
// infrastructure, and skips the test without it.
func accEnv(t *testing.T, name, what string) string {
	t.Helper()
	accStart(t)
	v := os.Getenv(name)
	if v == "" {
		t.Skipf("%s must name %s for this acceptance test (see e2e-tests/lib/acc-env.sh)", name, what)
	}
	return v
}

func accDockerEnvID(t *testing.T) string {
	return accEnv(t, "PORTAINER_ACC_DOCKER_ENV_ID", "the local Docker environment")
}

func accSwarmEnvID(t *testing.T) string {
	return accEnv(t, "PORTAINER_ACC_SWARM_ENV_ID", "a Docker environment of a Swarm manager")
}

func accK8sEnvID(t *testing.T) string {
	return accEnv(t, "PORTAINER_ACC_K8S_ENV_ID", "a Kubernetes environment")
}

// accName is a unique name for an object a test creates.
func accName(prefix string) string { return acctest.RandomWithPrefix("tfacc-" + prefix) }

// accConfig is the provider block plus the given configuration.
func accConfig(format string, args ...interface{}) string {
	return accProvider() + fmt.Sprintf(format, args...)
}

// accHTTPClient talks to the acceptance instances, which use self-signed
// certificates.
var accHTTPClient = &http.Client{
	Timeout:   60 * time.Second,
	Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
}

// accAPIRaw sends <method> <PORTAINER_ENDPOINT>/api<path> with the acceptance
// API key and returns the status and body. body is JSON-encoded unless it is
// a string or nil. headers are name/value pairs.
func accAPIRaw(t *testing.T, method, path string, body interface{}, headers ...string) (int, []byte) {
	t.Helper()
	base := strings.TrimSuffix(os.Getenv("PORTAINER_ENDPOINT"), "/")
	if !strings.HasSuffix(base, "/api") {
		base += "/api"
	}
	var reader io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		reader = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, base+path, reader) //nolint:gosec // the acceptance test Portainer from PORTAINER_ENDPOINT
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	req.Header.Set("X-API-Key", os.Getenv("PORTAINER_API_KEY"))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := accHTTPClient.Do(req) //nolint:gosec // the URL is the acceptance instance
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, out
}

// accAPI is accAPIRaw that fails the test on a status of 400 or more and
// decodes a JSON answer (nil for an empty one).
func accAPI(t *testing.T, method, path string, body interface{}, headers ...string) interface{} {
	t.Helper()
	status, out := accAPIRaw(t, method, path, body, headers...)
	if status >= 400 {
		t.Fatalf("%s %s: HTTP %d: %s", method, path, status, out)
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return nil
	}
	var v interface{}
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("%s %s: decoding %q: %v", method, path, out, err)
	}
	return v
}

// accJSON walks a decoded JSON value: string keys index objects, ints arrays.
// A missing element yields nil.
func accJSON(v interface{}, keys ...interface{}) interface{} {
	for _, k := range keys {
		switch key := k.(type) {
		case string:
			m, ok := v.(map[string]interface{})
			if !ok {
				return nil
			}
			v = m[key]
		case int:
			a, ok := v.([]interface{})
			if !ok || key >= len(a) {
				return nil
			}
			v = a[key]
		}
	}
	return v
}

// accJSONString formats a decoded JSON scalar the way jq -r would.
func accJSONString(v interface{}) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case float64:
		return fmt.Sprintf("%v", x)
	default:
		raw, _ := json.Marshal(x)
		return string(raw)
	}
}

// accWaitFor polls cond every interval until it returns true or timeout
// passes, and reports whether it did.
func accWaitFor(timeout, interval time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(interval)
	}
}

// accFile writes content to a file in a temporary directory of the test and
// returns its absolute path, for the attributes that read a local file.
func accFile(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// accAttr returns an attribute of a resource in state.
func accAttr(s *terraform.State, address, attr string) (string, error) {
	rs, ok := s.RootModule().Resources[address]
	if !ok {
		return "", fmt.Errorf("%s is not in state", address)
	}
	if attr == "id" {
		return rs.Primary.ID, nil
	}
	v, ok := rs.Primary.Attributes[attr]
	if !ok {
		return "", fmt.Errorf("%s has no attribute %s", address, attr)
	}
	return v, nil
}

// accCapture stores an attribute of a resource in *dst, for a later step or
// a PreConfig function.
func accCapture(address, attr string, dst *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		v, err := accAttr(s, address, attr)
		*dst = v
		return err
	}
}

// accCheck adapts a function to a TestCheckFunc.
func accCheck(f func(s *terraform.State) error) resource.TestCheckFunc { return f }

// accNotInState fails when secret appears in any attribute in state: what
// `terraform state pull | grep secret` checked in the bash suites.
func accNotInState(secret string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for addr, rs := range s.RootModule().Resources {
			for k, v := range rs.Primary.Attributes {
				if strings.Contains(v, secret) {
					return fmt.Errorf("the secret is in state: %s.%s", addr, k)
				}
			}
		}
		return nil
	}
}

// accPlanBefore is a plan check on the prior value of an attribute of a
// planned change: the value Read found, so the drift made outside Terraform.
type accPlanBefore struct {
	address, attr string
	check         func(v interface{}) error
}

func (c accPlanBefore) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for _, rc := range req.Plan.ResourceChanges {
		if rc.Address != c.address || rc.Change == nil {
			continue
		}
		before, _ := rc.Change.Before.(map[string]interface{})
		var v interface{} = before
		for _, k := range strings.Split(c.attr, ".") {
			v = accJSON(v, accPathKey(k))
		}
		if err := c.check(v); err != nil {
			resp.Error = fmt.Errorf("%s: prior %s: %w", c.address, c.attr, err)
		}
		return
	}
	resp.Error = fmt.Errorf("%s has no planned change", c.address)
}

func accPathKey(k string) interface{} {
	var i int
	if _, err := fmt.Sscanf(k, "%d", &i); err == nil && fmt.Sprint(i) == k {
		return i
	}
	return k
}

// accBeforeContains checks that the prior value of attr (a dot path, numbers
// index lists) contains substr, as expect_plan_contains did.
func accBeforeContains(address, attr, substr string) plancheck.PlanCheck {
	return accPlanBefore{address, attr, func(v interface{}) error {
		if s := accJSONString(v); !strings.Contains(s, substr) {
			return fmt.Errorf("%q does not contain %q", s, substr)
		}
		return nil
	}}
}

// accBeforeEquals checks the prior value of attr.
func accBeforeEquals(address, attr, want string) plancheck.PlanCheck {
	return accPlanBefore{address, attr, func(v interface{}) error {
		if s := accJSONString(v); s != want {
			return fmt.Errorf("is %q, want %q", s, want)
		}
		return nil
	}}
}

// accUpdate expects an in-place update of address.
func accUpdate(address string) plancheck.PlanCheck {
	return plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)
}

// accCreate expects address to be created.
func accCreate(address string) plancheck.PlanCheck {
	return plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate)
}

// accGone is a CheckDestroy that GETs path(id) for every resource of type
// typ left in the state and fails unless Portainer answers 404 (or 400 for
// the endpoints that reject an unknown ID that way).
func accGone(t *testing.T, typ string, path func(id string, attrs map[string]string) string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != typ {
				continue
			}
			p := path(rs.Primary.ID, rs.Primary.Attributes)
			status, body := accAPIRaw(t, http.MethodGet, p, nil)
			if status < 400 {
				return fmt.Errorf("%s %s still exists after destroy: GET %s answered %d: %s", typ, rs.Primary.ID, p, status, body)
			}
		}
		return nil
	}
}

// regexpAny is the ExpectError of a step that has to fail, whatever the error.
func regexpAny() *regexp.Regexp { return regexp.MustCompile(`(?s).+`) }

// accServerVersionLess reports whether the acceptance server is older than v.
func accServerVersionLess(t *testing.T, v string) bool {
	t.Helper()
	got := accJSONString(accJSON(accAPI(t, http.MethodGet, "/system/version", nil), "ServerVersion"))
	return versionLess(got, v)
}
