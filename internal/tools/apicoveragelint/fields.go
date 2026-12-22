package main

// The field check: for every request body of an operation on a covered path,
// the properties (nested ones down to -depth levels) that the requests the
// provider sends to that operation never set (requests.go says which names
// those are).

import (
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// bodyTypes are the request content types whose schema properties the
// provider has to send by name. Other types (raw files, text) have no fields.
var bodyTypes = []string{"application/json", "multipart/form-data", "application/x-www-form-urlencoded"}

var methods = []string{"get", "put", "post", "delete", "options", "head", "patch"}

// operation is one spec operation with a request body and its top-level
// request fields.
type operation struct {
	Method string // upper case
	Path   string
	Fields []string
}

// key identifies one request field of one operation.
func (o operation) key(field string) string { return o.Method + " " + o.Path + " " + field }

// specDoc is a parsed YAML file of a spec. Files are cached by absolute path
// because ~47 paths refer to the same per-area file.
type specDoc struct {
	file string
	root *yaml.Node
}

type specLoader struct{ docs map[string]*specDoc }

func (l *specLoader) load(file string) (*specDoc, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	if d, ok := l.docs[abs]; ok {
		return d, nil
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil, fmt.Errorf("%s: empty YAML document", file)
	}
	d := &specDoc{file: abs, root: root.Content[0]}
	l.docs[abs] = d
	return d, nil
}

// resolve follows a "$ref" ("other.yaml#/a/b", "#/a/b") relative to the file
// of doc. The tool never fetches anything: a referenced file must sit next to
// the file that refers to it.
func (l *specLoader) resolve(doc *specDoc, ref string) (*specDoc, *yaml.Node, error) {
	file, pointer, _ := strings.Cut(ref, "#")
	target := doc
	if file != "" {
		if strings.Contains(file, "://") {
			return nil, nil, fmt.Errorf("%s: remote $ref %q is not supported; download it next to the spec", doc.file, ref)
		}
		var err error
		if target, err = l.load(filepath.Join(filepath.Dir(doc.file), file)); err != nil {
			return nil, nil, err
		}
	}
	n := target.root
	for _, tok := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
		if tok == "" {
			continue
		}
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		if n = mapValue(n, tok); n == nil {
			return nil, nil, fmt.Errorf("%s: $ref %q does not resolve", doc.file, ref)
		}
	}
	return target, n, nil
}

// deref follows $ref chains of a node.
func (l *specLoader) deref(doc *specDoc, n *yaml.Node) (*specDoc, *yaml.Node, error) {
	for i := 0; n != nil && i < 32; i++ {
		ref := mapValue(n, "$ref")
		if ref == nil {
			return doc, n, nil
		}
		var err error
		if doc, n, err = l.resolve(doc, ref.Value); err != nil {
			return nil, nil, err
		}
	}
	return doc, n, nil
}

// mapValue returns the value of key in a YAML mapping, or nil.
func mapValue(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// readSpecOperations returns the operations of an openapi.yaml that have a
// JSON or form request body, with their request properties down to depth
// levels: "Name" at the top, "Parent.Name" for a property of the object (or
// of the array items) a top-level property holds, and so on. depth 1 lists
// the top-level properties only. Path items and schemas may $ref other files
// in the spec's directory.
func readSpecOperations(file string, depth int) ([]operation, error) {
	return readOperations(file, func(l *specLoader, doc *specDoc, method string, op *yaml.Node) ([]string, bool, error) {
		return l.requestFields(doc, mapValue(op, "requestBody"), depth)
	})
}

// readSpecResponses returns the GET operations of an openapi.yaml whose
// success response is a JSON object (or an array of objects), with the
// response properties down to depth levels.
func readSpecResponses(file string, depth int) ([]operation, error) {
	return readOperations(file, func(l *specLoader, doc *specDoc, method string, op *yaml.Node) ([]string, bool, error) {
		if method != "get" {
			return nil, false, nil
		}
		return l.responseFields(doc, mapValue(op, "responses"), depth)
	})
}

// readOperations walks the operations of an openapi.yaml; fields returns
// the fields of one, and whether it has any to check.
func readOperations(file string, fields func(l *specLoader, doc *specDoc, method string, op *yaml.Node) ([]string, bool, error)) ([]operation, error) {
	l := &specLoader{docs: map[string]*specDoc{}}
	doc, err := l.load(file)
	if err != nil {
		return nil, err
	}
	paths := mapValue(doc.root, "paths")
	if paths == nil {
		return nil, nil
	}
	var ops []operation
	for i := 0; i+1 < len(paths.Content); i += 2 {
		path := paths.Content[i].Value
		itemDoc, item, err := l.deref(doc, paths.Content[i+1])
		if err != nil {
			return nil, err
		}
		for _, m := range methods {
			op := mapValue(item, m)
			if op == nil {
				continue
			}
			f, ok, err := fields(l, itemDoc, m, op)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", strings.ToUpper(m), path, err)
			}
			if ok {
				ops = append(ops, operation{Method: strings.ToUpper(m), Path: path, Fields: f})
			}
		}
	}
	return ops, nil
}

// requestFields lists the properties of the first JSON or form schema of a
// requestBody. hasBody is false when the body is absent or of another type.
func (l *specLoader) requestFields(doc *specDoc, body *yaml.Node, depth int) (fields []string, hasBody bool, err error) {
	if body == nil {
		return nil, false, nil
	}
	if doc, body, err = l.deref(doc, body); err != nil {
		return nil, false, err
	}
	content := mapValue(body, "content")
	for _, t := range bodyTypes {
		media := mapValue(content, t)
		if media == nil {
			continue
		}
		fields, err := l.fieldList(doc, mapValue(media, "schema"), depth)
		return fields, err == nil, err
	}
	return nil, false, nil
}

// responseFields lists the properties of the JSON schema of the first
// success (2xx) response. ok is false when there is none or it has no
// properties (a plain string, a free-form map).
func (l *specLoader) responseFields(doc *specDoc, responses *yaml.Node, depth int) (fields []string, ok bool, err error) {
	if responses == nil || responses.Kind != yaml.MappingNode {
		return nil, false, nil
	}
	for i := 0; i+1 < len(responses.Content); i += 2 {
		if !strings.HasPrefix(responses.Content[i].Value, "2") {
			continue
		}
		rdoc, resp, err := l.deref(doc, responses.Content[i+1])
		if err != nil {
			return nil, false, err
		}
		media := mapValue(mapValue(resp, "content"), "application/json")
		if media == nil {
			continue
		}
		fields, err := l.fieldList(rdoc, mapValue(media, "schema"), depth)
		if err != nil {
			return nil, false, err
		}
		return fields, len(fields) > 0, nil
	}
	return nil, false, nil
}

// fieldList returns the sorted dotted property paths of a schema.
func (l *specLoader) fieldList(doc *specDoc, schema *yaml.Node, depth int) ([]string, error) {
	set := map[string]bool{}
	if depth < 1 {
		depth = 1
	}
	// An array body or response stands for its items.
	doc, schema, err := l.objectSchema(doc, schema)
	if err != nil {
		return nil, err
	}
	if err := l.schemaFields(doc, schema, "", 1, depth, set); err != nil {
		return nil, err
	}
	fields := make([]string, 0, len(set))
	for f := range set {
		fields = append(fields, f)
	}
	sort.Strings(fields)
	return fields, nil
}

// schemaFields adds the properties of a schema under prefix, and those of
// the objects they hold down to maxDepth levels. An array stands for its
// items, so "Parent.Name" is a property of the items of the array Parent.
func (l *specLoader) schemaFields(doc *specDoc, s *yaml.Node, prefix string, level, maxDepth int, into map[string]bool) error {
	var props []schemaProp
	if err := l.schemaProperties(doc, s, &props, map[string]bool{}, 0); err != nil {
		return err
	}
	for _, p := range props {
		name := prefix + p.name
		into[name] = true
		if level >= maxDepth {
			continue
		}
		cdoc, child, err := l.objectSchema(p.doc, p.node)
		if err != nil {
			return err
		}
		if child != nil {
			if err := l.schemaFields(cdoc, child, name+".", level+1, maxDepth, into); err != nil {
				return err
			}
		}
	}
	return nil
}

// objectSchema returns the schema a property's object fields live in: the
// property's own, or that of its (nested) array items.
func (l *specLoader) objectSchema(doc *specDoc, s *yaml.Node) (*specDoc, *yaml.Node, error) {
	for i := 0; i < 4 && s != nil; i++ {
		var err error
		if doc, s, err = l.deref(doc, s); err != nil {
			return nil, nil, err
		}
		items := mapValue(s, "items")
		if items == nil {
			return doc, s, nil
		}
		s = items
	}
	return doc, s, nil
}

// schemaProp is one property of a schema, with the file its schema is in.
type schemaProp struct {
	name string
	doc  *specDoc
	node *yaml.Node
}

// schemaProperties adds the properties of a schema, following $ref and
// merging allOf, oneOf and anyOf (the first schema naming a property wins).
// Free-form maps have none.
func (l *specLoader) schemaProperties(doc *specDoc, s *yaml.Node, into *[]schemaProp, seen map[string]bool, depth int) error {
	if s == nil || depth > 16 {
		return nil
	}
	doc, s, err := l.deref(doc, s)
	if err != nil {
		return err
	}
	if props := mapValue(s, "properties"); props != nil && props.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(props.Content); i += 2 {
			name := props.Content[i].Value
			if !seen[name] {
				seen[name] = true
				*into = append(*into, schemaProp{name: name, doc: doc, node: props.Content[i+1]})
			}
		}
	}
	for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
		list := mapValue(s, comb)
		if list == nil || list.Kind != yaml.SequenceNode {
			continue
		}
		for _, sub := range list.Content {
			if err := l.schemaProperties(doc, sub, into, seen, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

// providerFieldNames collects, lower-cased, every name the provider can send
// in a request body, from its non-test Go files (see collectNames). The
// check by name compares with it: a field counts as sent when any request
// of the provider uses that name. It is the fallback for operations no
// request could be attributed to (see requests.go).
func providerFieldNames(dir string) (map[string]bool, error) {
	pkg, err := parsePackage(dir)
	if err != nil {
		return nil, err
	}
	return globalNames(pkg), nil
}

func globalNames(pkg *pkgSource) map[string]bool {
	names := map[string]bool{}
	for _, f := range pkg.files {
		collectNames(f, names, namesRequest, pkg.funcs)
	}
	return names
}

// isFieldWriter reports whether a call writes a multipart field whose name is
// the first argument: WriteField, CreateFormFile, CreateFormField or a local
// helper named like addField.
func isFieldWriter(fun ast.Expr) bool {
	var name string
	switch f := fun.(type) {
	case *ast.Ident:
		name = f.Name
	case *ast.SelectorExpr:
		name = f.Sel.Name
	}
	switch name {
	case "WriteField", "CreateFormFile", "CreateFormField":
		return true
	}
	lower := strings.ToLower(name)
	return strings.HasPrefix(lower, "add") && strings.HasSuffix(lower, "field")
}

// fieldIgnore is one line of ignore-fields.txt. Method, Path and Field may be
// "*"; Field compares case-insensitively.
type fieldIgnore struct {
	Method, Path, Field string
	line                int
	used                bool
}

func (ig *fieldIgnore) matches(method, path, field string) bool {
	return (ig.Method == "*" || ig.Method == method) &&
		(ig.Path == "*" || ig.Path == path) &&
		fieldMatch(strings.Split(ig.Field, "."), strings.Split(field, "."))
}

// fieldMatch matches a dotted field path ("Parent.Name") against a pattern,
// segment by segment and case-insensitively. "*" matches one segment, or
// every remaining one when it ends the pattern ("Parent.*" is everything
// under Parent, "*" everything); a leading "**" matches any parents, so
// "**.Name" is Name at any depth.
func fieldMatch(pattern, field []string) bool {
	if len(pattern) == 0 {
		return len(field) == 0
	}
	if pattern[0] == "**" {
		for i := 0; i <= len(field); i++ {
			if fieldMatch(pattern[1:], field[i:]) {
				return true
			}
		}
		return false
	}
	if len(field) == 0 {
		return false
	}
	if pattern[0] == "*" {
		return len(pattern) == 1 || fieldMatch(pattern[1:], field[1:])
	}
	return strings.EqualFold(pattern[0], field[0]) && fieldMatch(pattern[1:], field[1:])
}

func (ig *fieldIgnore) String() string { return ig.Method + " " + ig.Path + " " + ig.Field }

// readFieldIgnore reads ignore-fields.txt: "<METHOD> <path> <field>  # reason"
// per line, the reason required.
func readFieldIgnore(file string) ([]*fieldIgnore, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var out []*fieldIgnore
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		entry, reason, _ := strings.Cut(line, "#")
		if strings.TrimSpace(reason) == "" {
			return nil, fmt.Errorf("%s:%d: %q has no reason after #", file, i+1, strings.TrimSpace(entry))
		}
		parts := strings.Fields(entry)
		if len(parts) != 3 {
			return nil, fmt.Errorf("%s:%d: want \"<METHOD> <path> <field>  # reason\", got %q", file, i+1, strings.TrimSpace(entry))
		}
		out = append(out, &fieldIgnore{Method: strings.ToUpper(parts[0]), Path: parts[1], Field: parts[2], line: i + 1})
	}
	return out, nil
}

// fieldReport is the outcome of the field check.
type fieldReport struct {
	Operations, Fields, Nested, Sent, Ignored int
	// Matched are the operations compared with the requests the provider
	// sends to them; the others are compared by name only.
	Matched int
	Missing []string // "<METHOD> <path> <field>"
	Stale   []string // ignore-fields.txt entries that match no unsent field
}

// sentNames says which names the provider sends to an operation.
type sentNames struct {
	// global are all the names the provider uses (the check by name).
	global map[string]bool
	// perRequest, when set, returns the names of the requests sent to one
	// operation, false when no request could be attributed to it: then
	// global applies, to its top-level fields only.
	perRequest func(method, path string) (requestNames, bool)
}

// fieldDepth is the nesting level of a dotted field path, 1 at the top.
func fieldDepth(f string) int { return strings.Count(f, ".") + 1 }

// checkFields compares the request fields of the operations on covered paths
// with the names the provider sends. ops may hold the same operation from
// several specs; each field is counted once. A nested field ("Parent.Name")
// counts as sent when its own name is among those sent, or it is part of an
// object sent back as read; it is only checked when its parent is sent, so
// an unsent or ignored object is reported once, and only for operations a
// request was attributed to when perRequest is set.
func checkFields(ops []operation, patterns [][]string, sent sentNames, ignores []*fieldIgnore) fieldReport {
	var r fieldReport
	seenOp := map[string]bool{}
	// status of each field key: true when sent.
	status := map[string]bool{}
	for _, op := range ops {
		if !matchesAny(op.Path, patterns) {
			continue
		}
		names, matched := requestNames{names: sent.global}, false
		if sent.perRequest != nil {
			if n, ok := sent.perRequest(op.Method, op.Path); ok {
				names, matched = n, true
			}
		}
		if !seenOp[op.Method+" "+op.Path] {
			seenOp[op.Method+" "+op.Path] = true
			r.Operations++
			if matched {
				r.Matched++
			}
		}
		fields := append([]string(nil), op.Fields...)
		sort.SliceStable(fields, func(i, j int) bool { return fieldDepth(fields[i]) < fieldDepth(fields[j]) })
		for _, f := range fields {
			k := op.key(f)
			if _, done := status[k]; done {
				continue
			}
			if i := strings.LastIndex(f, "."); i >= 0 {
				if !status[op.key(f[:i])] {
					continue // the parent is not sent
				}
				if sent.perRequest != nil && !matched {
					continue // names from anywhere say nothing about nesting
				}
				r.Nested++
			}
			r.Fields++
			if names.sends(f) {
				status[k] = true
				r.Sent++
				continue
			}
			status[k] = false
			ignored := false
			for _, ig := range ignores {
				if ig.matches(op.Method, op.Path, f) {
					ig.used = true
					ignored = true
				}
			}
			if ignored {
				r.Ignored++
			} else {
				r.Missing = append(r.Missing, k)
			}
		}
	}
	for _, ig := range ignores {
		if !ig.used {
			r.Stale = append(r.Stale, ig.String())
		}
	}
	sort.Strings(r.Missing)
	sort.Strings(r.Stale)
	return r
}
