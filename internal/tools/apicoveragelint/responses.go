package main

// The response report (-responses, informational, never fails): for every
// GET operation on a covered path that a request of the provider could be
// attributed to (requests.go), the properties of its success response, down
// to -response-depth levels, whose name the code reading the response never
// uses. Those are values Portainer returns that no resource or data source
// reads back: drift the provider cannot see, or attributes it could export.
//
// A name counts as read when the function that sends the GET request, or a
// function it calls that sends none itself, uses it as a json struct tag
// (the struct the response is decoded into), a string key, any string index
// (obj["Name"]) or a string argument of a package function
// (getString(obj, "Name")). A nested property is only reported when its
// parent is read, so an object nobody reads is reported once.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// responseGap is the unread response fields of one operation.
type responseGap struct {
	Op      string // "GET /path"
	Fields  int
	Unread  []string
	Matched bool
}

// responseGaps compares the response fields of ops with the names read by
// the provider's requests to them. read returns the names of the requests
// sent to an operation, false when none could be attributed.
func responseGaps(ops []operation, patterns [][]string, read func(method, path string) (requestNames, bool)) []responseGap {
	merged := map[string]map[string]bool{}
	var order []string
	for _, op := range ops {
		if !matchesAny(op.Path, patterns) {
			continue
		}
		k := op.Method + " " + op.Path
		if merged[k] == nil {
			merged[k] = map[string]bool{}
			order = append(order, k)
		}
		for _, f := range op.Fields {
			merged[k][f] = true
		}
	}
	sort.Strings(order)
	out := make([]responseGap, 0, len(order))
	for _, k := range order {
		method, path, _ := strings.Cut(k, " ")
		g := responseGap{Op: k}
		names, ok := read(method, path)
		if !ok {
			out = append(out, g)
			continue
		}
		g.Matched = true
		fields := make([]string, 0, len(merged[k]))
		for f := range merged[k] {
			fields = append(fields, f)
		}
		sort.Strings(fields)
		sort.SliceStable(fields, func(i, j int) bool { return fieldDepth(fields[i]) < fieldDepth(fields[j]) })
		readSet := map[string]bool{}
		for _, f := range fields {
			if i := strings.LastIndex(f, "."); i >= 0 && !readSet[f[:i]] {
				continue
			}
			g.Fields++
			if names.sends(f) {
				readSet[f] = true
			} else {
				g.Unread = append(g.Unread, f)
			}
		}
		sort.Strings(g.Unread)
		out = append(out, g)
	}
	return out
}

// responseReport prints the response report.
func responseReport(root string, specs []string, patterns [][]string, depth int) error {
	var ops []operation
	for _, file := range specs {
		o, err := readSpecResponses(file, depth)
		if err != nil {
			return err
		}
		ops = append(ops, o...)
	}
	idx, err := analyzeRequests(filepath.Join(root, "internal"))
	if err != nil {
		return err
	}
	gaps := responseGaps(ops, patterns, func(method, path string) (requestNames, bool) {
		r, ok := idx.names(method, path, namesResponse)
		r.whole = nil // a response is read field by field
		return r, ok
	})
	matched, fields, unread, withGaps := 0, 0, 0, 0
	for _, g := range gaps {
		if !g.Matched {
			continue
		}
		matched++
		fields += g.Fields
		unread += len(g.Unread)
		if len(g.Unread) > 0 {
			withGaps++
			fmt.Printf("info: %s: %d of %d response fields not read: %s\n", g.Op, len(g.Unread), g.Fields, strings.Join(g.Unread, ", "))
		}
	}
	fmt.Printf("apicoveragelint: responses (informational) — %d of %d response fields of %d GET operations are not read by the provider (%d operations with unread fields; %d more GET operations not attributed to a request).\n",
		unread, fields, matched, withGaps, len(gaps)-matched)
	return nil
}
