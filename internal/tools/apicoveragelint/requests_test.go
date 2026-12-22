package main

import (
	"net/http"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// nestedSpec has nested objects, array items, allOf and a $ref cycle.
const nestedSpec = `openapi: 3.0.0
paths:
  /things:
    post:
      requestBody:
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/thing'
    get:
      responses:
        "200":
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/thing'
components:
  schemas:
    thing:
      type: object
      properties:
        Name:
          type: string
        Config:
          allOf:
            - $ref: '#/components/schemas/config'
        Rules:
          type: array
          items:
            type: object
            properties:
              Port:
                type: integer
        Labels:
          type: object
          additionalProperties:
            type: string
    config:
      type: object
      properties:
        URL:
          type: string
        Self:
          $ref: '#/components/schemas/config'
`

func TestReadSpecOperationsNested(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"openapi.yaml": nestedSpec})
	file := filepath.Join(dir, "openapi.yaml")

	for depth, want := range map[int][]string{
		1: {"Config", "Labels", "Name", "Rules"},
		2: {"Config", "Config.Self", "Config.URL", "Labels", "Name", "Rules", "Rules.Port"},
		3: {"Config", "Config.Self", "Config.Self.Self", "Config.Self.URL", "Config.URL", "Labels", "Name", "Rules", "Rules.Port"},
	} {
		ops, err := readSpecOperations(file, depth)
		if err != nil {
			t.Fatal(err)
		}
		if len(ops) != 1 || !reflect.DeepEqual(ops[0].Fields, want) {
			t.Errorf("depth %d: got %+v, want fields %v", depth, ops, want)
		}
	}

	resp, err := readSpecResponses(file, 2)
	if err != nil {
		t.Fatal(err)
	}
	// The array response stands for its items.
	want := []string{"Config", "Config.Self", "Config.URL", "Labels", "Name", "Rules", "Rules.Port"}
	if len(resp) != 1 || resp[0].Method != http.MethodGet || !reflect.DeepEqual(resp[0].Fields, want) {
		t.Errorf("responses: got %+v", resp)
	}
}

func TestFieldMatch(t *testing.T) {
	for _, tc := range []struct {
		pattern, field string
		want           bool
	}{
		{"Name", "name", true},
		{"Name", "Config.Name", false},
		{"*", "Name", true},
		{"*", "Config.Self.URL", true},
		{"Config.*", "Config.URL", true},
		{"Config.*", "Config.Self.URL", true},
		{"Config.*", "Config", false},
		{"*.URL", "Config.URL", true},
		{"*.URL", "Config.Self.URL", false},
		{"**.URL", "URL", true},
		{"**.URL", "Config.Self.URL", true},
		{"**.URL", "Config.Self", false},
		{"Config.URL", "Config.URL", true},
	} {
		if got := fieldMatch(strings.Split(tc.pattern, "."), strings.Split(tc.field, ".")); got != tc.want {
			t.Errorf("fieldMatch(%q, %q) = %v, want %v", tc.pattern, tc.field, got, tc.want)
		}
	}
}

func TestRequestNamesSends(t *testing.T) {
	r := requestNames{names: map[string]bool{"name": true, "url": true}, whole: map[string]bool{"config": true}}
	for field, want := range map[string]bool{
		"Name":             true,
		"Other":            false,
		"Rules.URL":        true, // by its own name
		"Rules.Port":       false,
		"Config":           false, // the key itself is checked by name
		"Config.Anything":  true,  // sent back as read
		"Config.Self.Port": true,
	} {
		if got := r.sends(field); got != want {
			t.Errorf("sends(%q) = %v, want %v", field, got, want)
		}
	}
	if !(requestNames{whole: map[string]bool{"": true}}).sends("Anything.At.All") {
		t.Error("a whole body sends every field")
	}
}

func TestCheckFieldsPerRequest(t *testing.T) {
	ops := []operation{
		{Method: "POST", Path: "/things", Fields: []string{"Config", "Config.Self", "Config.URL", "Labels", "Name", "Rules", "Rules.Port"}},
		// No request attributed: compared by name, top level only.
		{Method: "PUT", Path: "/things", Fields: []string{"Name", "Rules", "Rules.Port"}},
	}
	patterns := [][]string{{"things"}}
	sent := sentNames{
		// "labels" is used elsewhere in the provider, not by the POST.
		global: map[string]bool{"name": true, "rules": true, "labels": true},
		perRequest: func(method, path string) (requestNames, bool) {
			if method != "POST" {
				return requestNames{}, false
			}
			return requestNames{names: map[string]bool{"name": true, "config": true, "url": true}}, true
		},
	}
	ignores := []*fieldIgnore{{Method: "*", Path: "*", Field: "**.Self"}}
	r := checkFields(ops, patterns, sent, ignores)

	want := []string{"POST /things Labels", "POST /things Rules"}
	if !reflect.DeepEqual(r.Missing, want) {
		t.Errorf("missing: got %v, want %v", r.Missing, want)
	}
	// POST: Config, Labels, Name, Rules, Config.Self, Config.URL (Rules.Port
	// is under an unsent parent); PUT: Name, Rules (Rules.Port is nested
	// in an operation compared by name).
	if r.Operations != 2 || r.Matched != 1 || r.Fields != 8 || r.Nested != 2 || r.Sent != 5 || r.Ignored != 1 || len(r.Stale) != 0 {
		t.Errorf("counts: %+v", r)
	}

	// -per-request=false: every operation by name, nested included.
	r = checkFields(ops, patterns, sentNames{global: sent.global}, nil)
	if want := []string{"POST /things Config", "POST /things Rules.Port", "PUT /things Rules.Port"}; !reflect.DeepEqual(r.Missing, want) {
		t.Errorf("by name: missing %v, want %v", r.Missing, want)
	}
}

// requestSource exercises the ways the provider builds requests.
const requestSource = `package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type APIClient struct{ Endpoint string }

// The helper chain: doJSON -> doJSONRequest -> net/http.
func doJSON(ctx context.Context, client *APIClient, method, urlStr string, body, out interface{}) error {
	return doJSONRequest(ctx, client, method, urlStr, body, out)
}

func doJSONRequest(ctx context.Context, client *APIClient, method, urlStr string, body, out interface{}) error {
	raw, _ := json.Marshal(body)
	reader := bytes.NewReader(raw)
	_, err := http.NewRequestWithContext(ctx, method, urlStr, reader)
	return err
}

// A helper with a fixed method.
func apiPOST(ctx context.Context, url string, payload []byte) {
	_, _ = http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(payload))
}

var thingKeys = map[string]string{"color": "FromTable"}

type thingPayload struct {
	Name   string ` + "`json:\"Name\"`" + `
	Config *thingConfig ` + "`json:\"Config\"`" + `
}

type thingConfig struct {
	URL string ` + "`json:\"URL\"`" + `
}

type thingResource struct{ client *APIClient }

// A payload builder: its names count for the caller's request.
func buildThing() map[string]interface{} {
	return map[string]interface{}{"FromBuilder": 1}
}

// readThing sends a request of its own: its names stay out of the caller's.
func (r *thingResource) readThing(ctx context.Context) {
	var out struct {
		FromRead string ` + "`json:\"FromRead\"`" + `
	}
	_ = doJSON(ctx, r.client, http.MethodGet, fmt.Sprintf("%s/things/%d", r.client.Endpoint, 1), nil, &out)
}

func (r *thingResource) target(id int) (int, string) {
	return id, fmt.Sprintf("%s/things/%d/target", r.client.Endpoint, id)
}

func (r *thingResource) Create(ctx context.Context) {
	payload := buildThing()
	payload["FromIndex"] = true
	for k, v := range thingKeys {
		_, _ = k, v
	}
	_ = doJSON(ctx, r.client, http.MethodPost, r.client.Endpoint+"/things", payload, nil)
	r.readThing(ctx)
}

func (r *thingResource) Update(ctx context.Context, exists bool) {
	method := http.MethodPost
	url := r.client.Endpoint + "/things/new"
	if exists {
		method = http.MethodPut
		url = fmt.Sprintf("%s/things/%d", r.client.Endpoint, 1)
	}
	_ = doJSON(ctx, r.client, method, url, thingPayload{}, nil)
}

func (r *thingResource) ReadModifyWrite(ctx context.Context) {
	current := map[string]interface{}{}
	_ = doJSON(ctx, r.client, http.MethodGet, r.client.Endpoint+"/things/rmw", nil, &current)
	current["Extra"] = 1
	_ = doJSON(ctx, r.client, http.MethodPut, r.client.Endpoint+"/things/rmw", current, nil)

	rule := map[string]interface{}{}
	_ = doJSON(ctx, r.client, http.MethodGet, fmt.Sprintf("%s/rules/%d", r.client.Endpoint, 1), nil, &rule)
	_ = doJSON(ctx, r.client, http.MethodPut, fmt.Sprintf("%s/rules/%d", r.client.Endpoint, 1), map[string]interface{}{"Rule": rule, "Note": "x"}, nil)
}

func (r *thingResource) Closure(ctx context.Context) {
	create := func(body interface{}, path string) error {
		return doJSON(ctx, r.client, http.MethodPost, r.client.Endpoint+path, body, nil)
	}
	_ = create(map[string]interface{}{"FromClosure": 1}, "/things/closure")
}

func (r *thingResource) Tuple(ctx context.Context) {
	_, url := r.target(1)
	_ = doJSON(ctx, r.client, http.MethodPost, url, map[string]interface{}{"FromTuple": 1}, nil)
	apiPOST(ctx, r.client.Endpoint+"/things/raw", []byte("{}"))
}

func (r *thingResource) Action(ctx context.Context, action string) {
	_ = doJSON(ctx, r.client, http.MethodPost, fmt.Sprintf("%s/things/%d/%s", r.client.Endpoint, 1, action), map[string]interface{}{"FromAction": 1}, nil)
}
`

func TestIndexRequests(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"provider.go": requestSource})
	idx, err := analyzeRequests(dir)
	if err != nil {
		t.Fatal(err)
	}
	sorted := func(m map[string]bool) []string {
		if len(m) == 0 {
			return nil
		}
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}

	for _, tc := range []struct {
		op        string
		ok        bool
		has, not  []string
		wholeKeys []string
	}{
		// Builder, index assignment and package table count; the names of
		// readThing (a request of its own) do not.
		{op: "POST /things", ok: true, has: []string{"frombuilder", "fromindex", "fromtable"}, not: []string{"fromread", "name"}},
		{op: "GET /things/{id}", ok: true, has: []string{"fromread"}},
		// Method and URL variables stand for every value assigned.
		{op: "PUT /things/{id}", ok: true, has: []string{"name", "config", "url"}, not: []string{"frombuilder"}},
		{op: "POST /things/new", ok: true, has: []string{"name"}},
		{op: "PUT /things/rmw", ok: true, wholeKeys: []string{""}},
		{op: "PUT /rules/{id}", ok: true, has: []string{"rule", "note"}, wholeKeys: []string{"rule"}},
		{op: "POST /things/closure", ok: true, has: []string{"fromclosure"}},
		{op: "POST /things/{id}/target", ok: true, has: []string{"fromtuple"}},
		{op: "POST /things/raw", ok: true},
		// A URL that only matches through a parameter is not attributed.
		{op: "POST /things/{id}/migrate", ok: false},
		{op: "DELETE /things", ok: false},
	} {
		method, path, _ := strings.Cut(tc.op, " ")
		r, ok := idx.names(method, path, namesRequest)
		if ok != tc.ok {
			t.Errorf("%s: attributed %v, want %v", tc.op, ok, tc.ok)
			continue
		}
		for _, n := range tc.has {
			if !r.names[n] {
				t.Errorf("%s: %q not among %v", tc.op, n, sorted(r.names))
			}
		}
		for _, n := range tc.not {
			if r.names[n] {
				t.Errorf("%s: %q among the names, want it left out", tc.op, n)
			}
		}
		if got := sorted(r.whole); !reflect.DeepEqual(got, tc.wholeKeys) {
			t.Errorf("%s: whole %v, want %v", tc.op, got, tc.wholeKeys)
		}
	}

	// Response names add string indexes read.
	if r, _ := idx.names("GET", "/things/{id}", namesResponse); !r.names["fromread"] {
		t.Errorf("response names: %v", sorted(r.names))
	}
}

func TestResponseGaps(t *testing.T) {
	ops := []operation{
		{Method: "GET", Path: "/things", Fields: []string{"Config", "Config.URL", "Name", "Rules", "Rules.Port"}},
		// The same operation from another spec adds its fields.
		{Method: "GET", Path: "/things", Fields: []string{"Extra"}},
		{Method: "GET", Path: "/other", Fields: []string{"Name"}},
		{Method: "GET", Path: "/uncovered", Fields: []string{"Name"}},
	}
	patterns := [][]string{{"things"}, {"other"}}
	gaps := responseGaps(ops, patterns, func(method, path string) (requestNames, bool) {
		if path == "/other" {
			return requestNames{}, false
		}
		return requestNames{names: map[string]bool{"name": true, "config": true}}, true
	})
	want := []responseGap{
		{Op: "GET /other"},
		{Op: "GET /things", Fields: 5, Unread: []string{"Config.URL", "Extra", "Rules"}, Matched: true},
	}
	if !reflect.DeepEqual(gaps, want) {
		t.Errorf("gaps:\n got %+v\nwant %+v", gaps, want)
	}
}
