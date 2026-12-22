package main

// Per-request analysis: which method and URL each request of the provider
// goes to, and which field names the code that builds it uses. The field
// check uses it to compare the fields of one spec operation with the names
// of the requests the provider sends to that operation only, instead of with
// every name the provider uses anywhere.
//
// It is static and syntactic (no type checking, so it works on a package that
// does not compile and needs no module downloads):
//
//   - A request is a call of http.NewRequest(WithContext) or of a request
//     helper. A package function becomes a request helper when it passes its
//     own parameters on as the method, URL or body of a request (doJSON ->
//     doJSONWithHeaders -> doJSONRequest -> http.NewRequestWithContext); the
//     helper's callers are then the requests, with the arguments they pass.
//   - The method is an http.MethodX constant or string literal; a local
//     variable stands for every value assigned to it. Anything else matches
//     any method.
//   - The URL is rendered as in the path check (render), with local
//     variables replaced by every value assigned to them.
//   - The names of a request are those of the function that sends it (json
//     tags of the struct types it mentions, map keys, index assignments,
//     multipart field names, see collectNames) plus those of the package
//     functions it calls that send no request themselves (payload builders),
//     three calls deep, and of the package-level variables they use (tables
//     of API field names). Functions that send requests of their own are
//     left out: their names belong to their own requests.
//   - A body that is a variable the function decodes a response into (read,
//     modify, write back) sends the whole object: every field counts as sent.
//
// A spec operation no request could be attributed to (a URL built in a way
// the renderer does not follow) falls back to the name-anywhere comparison.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// pkgSource is the parsed non-test Go files of the provider package.
type pkgSource struct {
	fset  *token.FileSet
	files []*ast.File
	// funcs are the function and method declarations with a body, by name.
	funcs map[string][]*ast.FuncDecl
	// types are the type declarations, by name (local ones included).
	types map[string][]ast.Expr
	// urlHelpers are functions returning a URL path (see render).
	urlHelpers map[string]string
	// vars are the values of package-level variables, by name
	// (var azureBlobSettingsKeys = map[string]string{...}).
	vars map[string][]ast.Expr
	// closures are the function literals assigned to a local variable
	// (send := func(...) {...}), as declarations named like the variable
	// with the receiver of the function they are in, and that function.
	closures map[*ast.FuncDecl]*ast.FuncDecl
	infos    map[*ast.FuncDecl]*funcInfo
}

func parsePackage(dir string) (*pkgSource, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	p := &pkgSource{
		fset:  token.NewFileSet(),
		funcs: map[string][]*ast.FuncDecl{},
		types: map[string][]ast.Expr{},
		vars:  map[string][]ast.Expr{},

		closures: map[*ast.FuncDecl]*ast.FuncDecl{},
		infos:    map[*ast.FuncDecl]*funcInfo{},
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(p.fset, file, nil, 0)
		if err != nil {
			return nil, err
		}
		p.files = append(p.files, f)
	}
	for _, f := range p.files {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				p.funcs[fn.Name.Name] = append(p.funcs[fn.Name.Name], fn)
				p.addClosures(fn)
			}
			if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
				for _, spec := range gd.Specs {
					vs := spec.(*ast.ValueSpec)
					for i, id := range vs.Names {
						if i < len(vs.Values) {
							p.vars[id.Name] = append(p.vars[id.Name], vs.Values[i])
						}
					}
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if ts, ok := n.(*ast.TypeSpec); ok {
				p.types[ts.Name.Name] = append(p.types[ts.Name.Name], ts.Type)
			}
			return true
		})
	}
	p.urlHelpers = urlHelpers(p.files)
	return p, nil
}

// addClosures records the function literals fn assigns to a variable.
func (p *pkgSource) addClosures(fn *ast.FuncDecl) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, rhs := range as.Rhs {
			lit, ok := rhs.(*ast.FuncLit)
			id, isIdent := as.Lhs[i].(*ast.Ident)
			if ok && isIdent {
				p.closures[&ast.FuncDecl{Recv: fn.Recv, Name: ast.NewIdent(id.Name), Type: lit.Type, Body: lit.Body}] = fn
			}
		}
		return true
	})
}

// funcKey names a function for the request helpers: "Type.method" for a
// method, the name otherwise.
func funcKey(fn *ast.FuncDecl) string {
	if fn.Recv != nil {
		return recvType(fn) + "." + fn.Name.Name
	}
	return fn.Name.Name
}

// urlHelpers finds functions such as addonURL(client, id) whose single
// statement returns a URL path; callers extend their result
// ("addonURL(...) + \"/access\"") and it stands in for the call.
func urlHelpers(files []*ast.File) map[string]string {
	helpers := map[string]string{}
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || len(fn.Body.List) != 1 {
				continue
			}
			if ret, ok := fn.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
				if s := render(ret.Results[0], nil); pathSegments(s) != nil {
					helpers[fn.Name.Name] = s
				}
			}
		}
	}
	return helpers
}

// requestSig says which arguments of a request call are the method, the URL
// and the body. -1 means the callee sets it itself: methods then lists the
// method it uses ("*" when unknown).
type requestSig struct {
	method, url int
	body        []int
	methods     []string
	// inner are the functions on the way to the request, whose own names
	// count for the body (a helper that builds part of the body).
	inner []*ast.FuncDecl
}

// primitives are the requests of net/http.
var primitives = map[string]requestSig{
	"NewRequest":            {method: 0, url: 1, body: []int{2}},
	"NewRequestWithContext": {method: 1, url: 2, body: []int{3}},
}

// funcInfo is what the analysis needs of one function.
type funcInfo struct {
	decl   *ast.FuncDecl
	pkg    *pkgSource
	params map[string]int             // parameter name -> index
	assign map[string][]assignment    // local variable -> the values assigned to it
	addrOf map[string][]*ast.CallExpr // variables -> the calls their address is passed to
}

type assignment struct {
	rhs ast.Expr
	// call is true when the variable is one of several results of rhs
	// ("v, err := f()"), the index-th.
	call  bool
	index int
}

// info returns the (cached) funcInfo of a function.
func (p *pkgSource) info(fn *ast.FuncDecl) *funcInfo {
	if fi, ok := p.infos[fn]; ok {
		return fi
	}
	fi := newFuncInfo(fn)
	fi.pkg = p
	p.infos[fn] = fi
	return fi
}

func newFuncInfo(fn *ast.FuncDecl) *funcInfo {
	fi := &funcInfo{decl: fn, params: map[string]int{}, assign: map[string][]assignment{}, addrOf: map[string][]*ast.CallExpr{}}
	i := 0
	for _, field := range fn.Type.Params.List {
		if len(field.Names) == 0 {
			i++
			continue
		}
		for _, n := range field.Names {
			fi.params[n.Name] = i
			i++
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok != token.ASSIGN && x.Tok != token.DEFINE {
				return true
			}
			if len(x.Lhs) == len(x.Rhs) {
				for i, lhs := range x.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						fi.assign[id.Name] = append(fi.assign[id.Name], assignment{rhs: x.Rhs[i]})
					}
				}
			} else if len(x.Rhs) == 1 {
				for i, lhs := range x.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						fi.assign[id.Name] = append(fi.assign[id.Name], assignment{rhs: x.Rhs[0], call: true, index: i})
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if i < len(x.Values) {
					fi.assign[id.Name] = append(fi.assign[id.Name], assignment{rhs: x.Values[i]})
				}
			}
		case *ast.CallExpr:
			for _, a := range x.Args {
				if u, ok := a.(*ast.UnaryExpr); ok && u.Op == token.AND {
					if id, ok := u.X.(*ast.Ident); ok {
						fi.addrOf[id.Name] = append(fi.addrOf[id.Name], x)
					}
				}
			}
		}
		return true
	})
	return fi
}

// paramsOf returns the parameter indexes an expression is computed from,
// following local variables.
func (fi *funcInfo) paramsOf(e ast.Expr) []int {
	set := map[int]bool{}
	seen := map[string]bool{}
	var walk func(n ast.Node)
	walk = func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			if i, ok := fi.params[id.Name]; ok {
				set[i] = true
				return true
			}
			if seen[id.Name] {
				return true
			}
			seen[id.Name] = true
			for _, a := range fi.assign[id.Name] {
				walk(a.rhs)
			}
			return true
		})
	}
	walk(e)
	out := make([]int, 0, len(set))
	for i := range set {
		out = append(out, i)
	}
	sort.Ints(out)
	return out
}

// renderAll renders a URL expression like render, with a local variable
// standing for every value assigned to it. At most 32 renderings.
func (fi *funcInfo) renderAll(e ast.Expr, helpers map[string]string, seen map[string]bool) []string {
	const limit = 32
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			var out []string
			for _, l := range fi.renderAll(x.X, helpers, seen) {
				for _, r := range fi.renderAll(x.Y, helpers, seen) {
					if len(out) < limit {
						out = append(out, l+r)
					}
				}
			}
			return out
		}
	case *ast.ParenExpr:
		return fi.renderAll(x.X, helpers, seen)
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "fmt" && sel.Sel.Name == "Sprintf" && len(x.Args) > 0 {
				return fi.renderAll(x.Args[0], helpers, seen)
			}
		}
		if out := fi.renderReturns(x, 0, helpers, seen); len(out) > 0 {
			return out
		}
	case *ast.Ident:
		if _, isParam := fi.params[x.Name]; isParam || seen[x.Name] || len(fi.assign[x.Name]) == 0 {
			return []string{param}
		}
		seen[x.Name] = true
		defer delete(seen, x.Name)
		var out []string
		for _, a := range fi.assign[x.Name] {
			if a.call {
				if call, ok := a.rhs.(*ast.CallExpr); ok {
					out = append(out, fi.renderReturns(call, a.index, helpers, seen)...)
				}
				continue
			}
			out = append(out, fi.renderAll(a.rhs, helpers, seen)...)
		}
		if len(out) == 0 {
			return []string{param}
		}
		if len(out) > limit {
			out = out[:limit]
		}
		return out
	}
	return []string{render(e, helpers)}
}

// renderReturns renders the index-th result of a call of a package
// function that builds a URL (id, url := r.target(...)): what its return
// statements hold there, when that is a path. Two calls deep.
func (fi *funcInfo) renderReturns(call *ast.CallExpr, index int, helpers map[string]string, seen map[string]bool) []string {
	if fi.pkg == nil || seen["call()"] && seen["call()2"] {
		return nil
	}
	mark := "call()"
	if seen[mark] {
		mark = "call()2"
	}
	seen[mark] = true
	defer delete(seen, mark)
	var out []string
	for _, callee := range fi.pkg.callees(fi.decl, call) {
		cfi := fi.pkg.info(callee)
		ast.Inspect(callee.Body, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			ret, ok := n.(*ast.ReturnStmt)
			if !ok || index >= len(ret.Results) {
				return true
			}
			for _, s := range cfi.renderAll(ret.Results[index], helpers, map[string]bool{mark: true}) {
				if pathSegments(s) != nil {
					out = append(out, s)
				}
			}
			return true
		})
	}
	return out
}

// methodsOf resolves a method argument: upper-case method names, "*" for
// unknown.
func (fi *funcInfo) methodsOf(e ast.Expr, seen map[string]bool) []string {
	switch x := e.(type) {
	case *ast.BasicLit:
		if s, err := strconv.Unquote(x.Value); err == nil && s != "" {
			return []string{strings.ToUpper(s)}
		}
	case *ast.SelectorExpr:
		if pkg, ok := x.X.(*ast.Ident); ok && pkg.Name == "http" && strings.HasPrefix(x.Sel.Name, "Method") {
			return []string{strings.ToUpper(strings.TrimPrefix(x.Sel.Name, "Method"))}
		}
	case *ast.ParenExpr:
		return fi.methodsOf(x.X, seen)
	case *ast.Ident:
		if seen[x.Name] || len(fi.assign[x.Name]) == 0 {
			break
		}
		seen[x.Name] = true
		var out []string
		for _, a := range fi.assign[x.Name] {
			if a.call {
				return []string{"*"}
			}
			out = append(out, fi.methodsOf(a.rhs, seen)...)
		}
		return out
	}
	return []string{"*"}
}

// requestSite is one request the provider sends.
type requestSite struct {
	Methods  []string   // upper case, "*" for any
	Patterns [][]string // URL path patterns, as pathSegments
	// Funcs are the functions whose names describe the body: the sender
	// and the helpers on the way.
	Funcs []*ast.FuncDecl
	// Whole are the (lower-case) top-level fields whose value is an
	// object decoded from a response and written back, so every field
	// under them is sent; "" stands for the whole body.
	Whole map[string]bool
	Pos   string
}

// requestIndex is the result of the per-request analysis.
type requestIndex struct {
	pkg   *pkgSource
	sites []*requestSite
	// senders are the functions that send a request themselves; their
	// names are not added to their callers' requests.
	senders map[*ast.FuncDecl]bool
	helpers map[string]requestSig
	cache   map[string]map[string]bool
}

// calleeName returns the name a call is made by: the function name or the
// method name of a selector.
func calleeName(call *ast.CallExpr) string {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

// requestSigOf returns the signature of a call from a function that sends
// a request: net/http's, or that of the request helper (by funcKey) the
// call resolves to (see callees).
func (p *pkgSource) requestSigOf(from *ast.FuncDecl, call *ast.CallExpr, helpers map[string]requestSig) (requestSig, bool) {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "http" {
			sig, ok := primitives[sel.Sel.Name]
			return sig, ok
		}
	}
	if id, ok := call.Fun.(*ast.Ident); ok {
		// A closure of the calling function.
		if sig, ok := helpers[closureKey(from, id.Name)]; ok {
			return sig, true
		}
	}
	for _, callee := range p.callees(from, call) {
		if sig, ok := helpers[funcKey(callee)]; ok {
			return sig, true
		}
	}
	return requestSig{}, false
}

// closureKey names a closure for the request helpers.
func closureKey(owner *ast.FuncDecl, name string) string {
	return "closure:" + funcKey(owner) + ":" + strconv.Itoa(int(owner.Pos())) + ":" + name
}

func argAt(call *ast.CallExpr, i int) ast.Expr {
	if i < 0 || i >= len(call.Args) {
		return nil
	}
	return call.Args[i]
}

// analyzeRequests finds the requests of the provider package in dir.
func analyzeRequests(dir string) (*requestIndex, error) {
	pkg, err := parsePackage(dir)
	if err != nil {
		return nil, err
	}
	return indexRequests(pkg), nil
}

func indexRequests(pkg *pkgSource) *requestIndex {
	var all []*funcInfo
	for _, f := range pkg.files {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				all = append(all, pkg.info(fn))
			}
		}
	}
	// key names a function for helpers; from is the function its calls are
	// resolved from (the enclosing one for a closure).
	key := map[*ast.FuncDecl]string{}
	from := map[*ast.FuncDecl]*ast.FuncDecl{}
	for _, fi := range all {
		key[fi.decl], from[fi.decl] = funcKey(fi.decl), fi.decl
	}
	closures := make([]*funcInfo, 0, len(pkg.closures))
	for c, owner := range pkg.closures {
		fi := pkg.info(c)
		closures = append(closures, fi)
		key[c], from[c] = closureKey(owner, c.Name.Name), owner
	}
	sort.Slice(closures, func(i, j int) bool { return closures[i].decl.Pos() < closures[j].decl.Pos() })
	// Closures first: their requests are templates, not the enclosing
	// function's.
	ordered := make([]*funcInfo, 0, len(closures)+len(all))
	ordered = append(ordered, closures...)
	ordered = append(ordered, all...)
	all = ordered

	// Request helpers: functions that pass a parameter on as the URL of a
	// request, found until no new one turns up (helpers of helpers).
	helpers := map[string]requestSig{}
	template := map[*ast.CallExpr]bool{}
	for round := 0; round < 8; round++ {
		changed := false
		for _, fi := range all {
			name := key[fi.decl]
			if _, ok := helpers[name]; ok {
				continue
			}
			ast.Inspect(fi.decl.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || template[call] {
					return true
				}
				sig, ok := pkg.requestSigOf(from[fi.decl], call, helpers)
				if !ok || sig.url < 0 {
					return true
				}
				urlArg := argAt(call, sig.url)
				if urlArg == nil {
					return true
				}
				// The URL comes from a parameter and renders to no
				// path of its own: the caller passes it.
				urlParams := fi.paramsOf(urlArg)
				if len(urlParams) == 0 || hasPath(fi.renderAll(urlArg, pkg.urlHelpers, map[string]bool{})) {
					return true
				}
				h := requestSig{method: -1, url: urlParams[len(urlParams)-1], inner: append([]*ast.FuncDecl{fi.decl}, sig.inner...)}
				if sig.method >= 0 {
					if m := argAt(call, sig.method); m != nil {
						if p := fi.paramsOf(m); len(p) == 1 {
							h.method = p[0]
						} else {
							h.methods = fi.methodsOf(m, map[string]bool{})
						}
					}
				} else {
					h.methods = sig.methods
				}
				for _, b := range sig.body {
					if a := argAt(call, b); a != nil {
						h.body = append(h.body, fi.paramsOf(a)...)
					}
				}
				helpers[name] = h
				template[call] = true
				changed = true
				return false
			})
		}
		if !changed {
			break
		}
	}

	idx := &requestIndex{pkg: pkg, senders: map[*ast.FuncDecl]bool{}, helpers: helpers, cache: map[string]map[string]bool{}}
	type pendingBody struct {
		site *requestSite
		fi   *funcInfo
		body ast.Expr
	}
	var bodies []pendingBody
	for _, fi := range all {
		if _, isClosure := pkg.closures[fi.decl]; isClosure {
			continue // its requests are found in the enclosing function
		}
		if _, isHelper := helpers[key[fi.decl]]; isHelper {
			idx.senders[fi.decl] = true
		}
		ast.Inspect(fi.decl.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || template[call] {
				return true
			}
			sig, ok := pkg.requestSigOf(fi.decl, call, helpers)
			if !ok {
				return true
			}
			idx.senders[fi.decl] = true
			site := &requestSite{Funcs: append([]*ast.FuncDecl{fi.decl}, sig.inner...), Whole: map[string]bool{}}
			pos := pkg.fset.Position(call.Pos())
			site.Pos = filepath.Base(pos.Filename) + ":" + strconv.Itoa(pos.Line)
			if m := argAt(call, sig.method); m != nil {
				site.Methods = fi.methodsOf(m, map[string]bool{})
			} else if len(sig.methods) > 0 {
				site.Methods = sig.methods
			} else {
				site.Methods = []string{"*"}
			}
			if u := argAt(call, sig.url); u != nil {
				for _, s := range fi.renderAll(u, pkg.urlHelpers, map[string]bool{}) {
					if segs := pathSegments(s); segs != nil {
						site.Patterns = append(site.Patterns, segs)
					}
				}
			}
			for _, b := range sig.body {
				if a := argAt(call, b); a != nil {
					bodies = append(bodies, pendingBody{site, fi, a})
				}
			}
			idx.sites = append(idx.sites, site)
			return true
		})
	}
	// Known only now that every sender is.
	for _, b := range bodies {
		idx.wholeFields(b.fi, b.body, b.site.Whole)
	}
	return idx
}

func hasPath(rendered []string) bool {
	for _, s := range rendered {
		if pathSegments(s) != nil {
			return true
		}
	}
	return false
}

// wholeFields adds to into the parts of a body that are objects decoded
// from a response (see wholeObject): "" when the body itself is one, the
// key when a map literal's value is one ({"AlertingRule": rule} with rule
// read back from GET), directly or through the variable holding it.
func (idx *requestIndex) wholeFields(fi *funcInfo, body ast.Expr, into map[string]bool) {
	if idx.wholeObject(fi, body) {
		into[""] = true
		return
	}
	lits := []ast.Expr{stripExpr(body)}
	if id, ok := lits[0].(*ast.Ident); ok {
		for _, a := range fi.assign[id.Name] {
			if !a.call {
				lits = append(lits, stripExpr(a.rhs))
			}
		}
	}
	for _, l := range lits {
		cl, ok := l.(*ast.CompositeLit)
		if !ok {
			continue
		}
		for _, elt := range cl.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := kv.Key.(*ast.BasicLit)
			if !ok || key.Kind != token.STRING {
				continue
			}
			if k, err := strconv.Unquote(key.Value); err == nil && idx.wholeObject(fi, kv.Value) {
				into[strings.ToLower(k)] = true
			}
		}
	}
}

// stripExpr removes parentheses and & or * in front of an expression.
func stripExpr(e ast.Expr) ast.Expr {
	for {
		switch x := e.(type) {
		case *ast.UnaryExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return e
		}
	}
}

// wholeObject reports whether a body is a variable the function decodes a
// response into (its address is passed to json.Unmarshal, a Decode method,
// a request or a function that sends one, or it is the result of a call of
// a function that sends a request) and so carries every field of the object
// as read.
func (idx *requestIndex) wholeObject(fi *funcInfo, body ast.Expr) bool {
	for {
		switch x := body.(type) {
		case *ast.UnaryExpr:
			body = x.X
			continue
		case *ast.ParenExpr:
			body = x.X
			continue
		}
		break
	}
	id, ok := body.(*ast.Ident)
	if !ok {
		return false
	}
	for _, call := range fi.addrOf[id.Name] {
		if n := calleeName(call); n == "Unmarshal" || n == "Decode" {
			return true
		}
		if _, isSig := idx.pkg.requestSigOf(fi.decl, call, idx.helpers); isSig {
			return true
		}
		for _, callee := range idx.pkg.callees(fi.decl, call) {
			if idx.senders[callee] {
				return true
			}
		}
	}
	for _, a := range fi.assign[id.Name] {
		call, ok := a.rhs.(*ast.CallExpr)
		if !ok {
			continue
		}
		if _, isSig := idx.pkg.requestSigOf(fi.decl, call, idx.helpers); isSig {
			continue
		}
		for _, callee := range idx.pkg.callees(fi.decl, call) {
			if idx.senders[callee] {
				return true
			}
		}
	}
	return false
}

// matchSites returns the requests sent to an operation: those whose URL
// pattern matches the path with every literal segment of the path matched
// literally. A pattern that only matches through a parameter
// ("stacks/{}/{}" for "/stacks/{id}/migrate", an action chosen at run time)
// may send anything; such an operation is left to the check by name.
func (idx *requestIndex) matchSites(method, specPath string) []*requestSite {
	want := strings.Split(strings.Trim(specParam.ReplaceAllString(specPath, param), "/"), "/")
	var exact []*requestSite
	for _, s := range idx.sites {
		if !containsMethod(s.Methods, method) {
			continue
		}
		best := 0 // 0 no match, 1 loose, 2 exact
		for _, p := range s.Patterns {
			if !segmentsMatch(p, want) {
				continue
			}
			m := 2
			for i := range p {
				if p[i] == param && want[i] != param {
					m = 1
				}
			}
			if m > best {
				best = m
			}
		}
		if best == 2 {
			exact = append(exact, s)
		}
	}
	return exact
}

func containsMethod(methods []string, m string) bool {
	for _, x := range methods {
		if x == m || x == "*" {
			return true
		}
	}
	return false
}

// requestNames are the names of the requests sent to one operation.
type requestNames struct {
	names map[string]bool // lower case
	// whole are the lower-case top-level fields sent as a whole decoded
	// object, "" for the whole body (see requestSite.Whole).
	whole map[string]bool
}

// sends reports whether a field ("Parent.Name") counts as sent: its own
// name is used, or it is part of an object sent as a whole.
func (r requestNames) sends(field string) bool {
	if r.whole[""] {
		return true
	}
	top, _, nested := strings.Cut(field, ".")
	if nested && r.whole[strings.ToLower(top)] {
		return true
	}
	leaf := field
	if i := strings.LastIndex(field, "."); i >= 0 {
		leaf = field[i+1:]
	}
	return r.names[strings.ToLower(leaf)]
}

// names returns the names of the requests sent to an operation, false when
// no request could be attributed to it. mode is namesRequest or
// namesResponse (see collectNames).
func (idx *requestIndex) names(method, specPath string, mode nameMode) (requestNames, bool) {
	sites := idx.matchSites(method, specPath)
	if len(sites) == 0 {
		return requestNames{}, false
	}
	r := requestNames{names: map[string]bool{}, whole: map[string]bool{}}
	for _, s := range sites {
		for k := range s.Whole {
			r.whole[k] = true
		}
		for _, fn := range s.Funcs {
			for n := range idx.funcNames(fn, mode) {
				r.names[n] = true
			}
		}
	}
	return r, true
}

// funcNames returns the names of a function and of the functions it calls
// that send no request themselves, three calls deep.
func (idx *requestIndex) funcNames(fn *ast.FuncDecl, mode nameMode) map[string]bool {
	pos := idx.pkg.fset.Position(fn.Pos())
	key := pos.Filename + ":" + strconv.Itoa(pos.Line) + ":" + strconv.Itoa(int(mode))
	if n, ok := idx.cache[key]; ok {
		return n
	}
	names := map[string]bool{}
	visited := map[*ast.FuncDecl]bool{}
	typesSeen := map[string]bool{}
	var walk func(fn *ast.FuncDecl, depth int)
	walk = func(fn *ast.FuncDecl, depth int) {
		if visited[fn] {
			return
		}
		visited[fn] = true
		collectNames(fn, names, mode, idx.pkg.funcs)
		ast.Inspect(fn, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				if _, ok := idx.pkg.types[x.Name]; ok {
					idx.typeNames(x.Name, names, typesSeen)
				}
				// A package-level variable such as a table of the API
				// field names: its value's names.
				if vals, ok := idx.pkg.vars[x.Name]; ok && !typesSeen["var "+x.Name] {
					typesSeen["var "+x.Name] = true
					for _, v := range vals {
						collectNames(v, names, mode, idx.pkg.funcs)
					}
				}
			case *ast.CallExpr:
				if depth >= 3 {
					return true
				}
				for _, callee := range idx.pkg.callees(fn, x) {
					if !idx.senders[callee] {
						walk(callee, depth+1)
					}
				}
			}
			return true
		})
	}
	walk(fn, 0)
	idx.cache[key] = names
	return names
}

// callees resolves a call to package functions: a plain call by name, a
// method call on the receiver to the methods of the same type, any other
// method call to the methods of that name on a type the caller mentions,
// else to all of them when there are at most three.
func (p *pkgSource) callees(from *ast.FuncDecl, call *ast.CallExpr) []*ast.FuncDecl {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		var out []*ast.FuncDecl
		for _, fn := range p.funcs[f.Name] {
			if fn.Recv == nil {
				out = append(out, fn)
			}
		}
		return out
	case *ast.SelectorExpr:
		var methods []*ast.FuncDecl
		for _, fn := range p.funcs[f.Sel.Name] {
			if fn.Recv != nil {
				methods = append(methods, fn)
			}
		}
		if x, ok := f.X.(*ast.Ident); ok && from.Recv != nil && len(from.Recv.List) == 1 && len(from.Recv.List[0].Names) == 1 && from.Recv.List[0].Names[0].Name == x.Name {
			recv := recvType(from)
			var same []*ast.FuncDecl
			for _, m := range methods {
				if recvType(m) == recv {
					same = append(same, m)
				}
			}
			return same
		}
		// Methods of the types the caller mentions (a variable of the
		// model type whose method is called), else any when few.
		mentioned := map[string]bool{}
		ast.Inspect(from, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				mentioned[id.Name] = true
			}
			return true
		})
		var typed []*ast.FuncDecl
		for _, m := range methods {
			if mentioned[recvType(m)] {
				typed = append(typed, m)
			}
		}
		if len(typed) > 0 {
			return typed
		}
		if len(methods) <= 3 {
			return methods
		}
	}
	return nil
}

func recvType(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	t := fn.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// typeNames adds the json names of a declared type and of the types of its
// fields.
func (idx *requestIndex) typeNames(name string, into map[string]bool, seen map[string]bool) {
	if seen[name] {
		return
	}
	seen[name] = true
	for _, t := range idx.pkg.types[name] {
		idx.exprTypeNames(t, into, seen)
	}
}

func (idx *requestIndex) exprTypeNames(t ast.Expr, into map[string]bool, seen map[string]bool) {
	switch x := t.(type) {
	case *ast.Ident:
		if _, ok := idx.pkg.types[x.Name]; ok {
			idx.typeNames(x.Name, into, seen)
		}
	case *ast.StarExpr:
		idx.exprTypeNames(x.X, into, seen)
	case *ast.ArrayType:
		idx.exprTypeNames(x.Elt, into, seen)
	case *ast.MapType:
		idx.exprTypeNames(x.Value, into, seen)
	case *ast.StructType:
		for _, f := range x.Fields.List {
			if name := jsonTagName(f); name != "" {
				into[strings.ToLower(name)] = true
			}
			idx.exprTypeNames(f.Type, into, seen)
		}
	}
}

// jsonTagName returns the json name of a struct field's tag, "" when it has
// none or is "-".
func jsonTagName(f *ast.Field) string {
	if f.Tag == nil {
		return ""
	}
	tag, err := strconv.Unquote(f.Tag.Value)
	if err != nil {
		return ""
	}
	name, _, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")
	if name == "-" {
		return ""
	}
	return name
}

type nameMode int

const (
	// namesRequest are the names a request body can be written with.
	namesRequest nameMode = iota
	// namesResponse adds the names a decoded response can be read with:
	// any string index (obj["Name"]) and string arguments of package
	// functions (getString(obj, "Name")).
	namesResponse
)

// collectNames adds, lower-cased, the names node uses as a request field:
//   - json struct tag names,
//   - string keys of composite literals (map[string]any{"Name": ...}) and
//     the string values of map[string]string literals, which map attribute
//     names to API field names,
//   - string indexes assigned to (body["Name"] = ...),
//   - multipart field names: the first string argument of WriteField,
//     CreateFormFile and helpers named like addField, the first element of
//     [2]string{"Name", value} pairs and Field: "Name" in multipartFile.
//
// Portainer decodes JSON case-insensitively, hence the lower case. funcs are
// the package functions (for namesResponse).
func collectNames(node ast.Node, names map[string]bool, mode nameMode, funcs map[string][]*ast.FuncDecl) {
	add := func(e ast.Expr) {
		if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil && s != "" && !strings.ContainsAny(s, " /\n\t") {
				names[strings.ToLower(s)] = true
			}
		}
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Field:
			if name := jsonTagName(x); name != "" {
				names[strings.ToLower(name)] = true
			}
		case *ast.KeyValueExpr:
			add(x.Key)
			if id, ok := x.Key.(*ast.Ident); ok && id.Name == "Field" {
				add(x.Value)
			}
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				if ix, ok := lhs.(*ast.IndexExpr); ok {
					add(ix.Index)
				}
			}
		case *ast.IndexExpr:
			if mode == namesResponse {
				add(x.Index)
			}
		case *ast.CallExpr:
			if isFieldWriter(x.Fun) && len(x.Args) > 0 {
				add(x.Args[0])
			}
			if mode == namesResponse {
				if _, ok := funcs[calleeName(x)]; ok {
					for _, a := range x.Args {
						add(a)
					}
				}
			}
		case *ast.CompositeLit:
			// map[string]string{"storage_account_key": "StorageAccountKey"}
			// maps attribute names to API field names.
			if m, ok := x.Type.(*ast.MapType); ok {
				if v, ok := m.Value.(*ast.Ident); ok && v.Name == "string" {
					for _, elt := range x.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok {
							add(kv.Value)
						}
					}
				}
			}
			if arr, ok := x.Type.(*ast.ArrayType); ok && arr.Len != nil && len(x.Elts) == 2 {
				if elt, ok := arr.Elt.(*ast.Ident); ok && elt.Name == "string" {
					add(x.Elts[0])
				}
			}
		}
		return true
	})
}

// explain prints the requests attributed to one operation ("PUT /stacks/{id}")
// and the names they use: what the field check compares that operation with.
func explain(root, op string) error {
	method, path, ok := strings.Cut(strings.TrimSpace(op), " ")
	if !ok {
		return fmt.Errorf("-explain wants \"<METHOD> <path>\", got %q", op)
	}
	idx, err := analyzeRequests(filepath.Join(root, "internal"))
	if err != nil {
		return err
	}
	method = strings.ToUpper(method)
	sites := idx.matchSites(method, path)
	if len(sites) == 0 {
		fmt.Printf("%s %s: no request of the provider attributed; the field check compares by name only\n", method, path)
		return nil
	}
	for _, s := range sites {
		fns := make([]string, 0, len(s.Funcs))
		for _, fn := range s.Funcs {
			fns = append(fns, fn.Name.Name)
		}
		whole := make([]string, 0, len(s.Whole))
		for k := range s.Whole {
			if k == "" {
				k = "(body)"
			}
			whole = append(whole, k)
		}
		sort.Strings(whole)
		fmt.Printf("%s %s: %s in %s (methods %s; sent as read back: %s)\n", method, path, s.Pos, strings.Join(fns, " <- "), strings.Join(s.Methods, ","), strings.Join(whole, ", "))
	}
	r, _ := idx.names(method, path, namesRequest)
	list := make([]string, 0, len(r.names))
	for n := range r.names {
		list = append(list, n)
	}
	sort.Strings(list)
	fmt.Printf("names: %s\n", strings.Join(list, " "))
	return nil
}
