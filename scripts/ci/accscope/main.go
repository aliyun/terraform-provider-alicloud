// ACC impact selection from Git snapshots. This program never builds Provider packages.
package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const module = "github.com/aliyun/terraform-provider-alicloud/"
const framework = "github.com/hashicorp/terraform-plugin-framework/"
const acctestPackage = "alicloud/acctest"
const unresolvedAccountSite = "unresolved"

// inModule reports whether pkg identifies a package declared inside this
// repository: a directory form ("alicloud/service/dts") or a declaration id
// form ("alicloud/service/dts#dts", "alicloud#provider"). Anything else names
// a package from another module, whose declarations this repo cannot own.
func inModule(pkg string) bool {
	return pkg == "alicloud" || strings.HasPrefix(pkg, "alicloud/") || strings.HasPrefix(pkg, "alicloud#")
}

type reference struct {
	pkg, name, receiver string
	method, factory     bool
	optionalCallback    bool
	pointer             bool
	line                int
	field               string
	resultIndex         int
}

type declaration struct {
	id, pkg, name, file, receiver, hash string
	refs                                []reference
	results                             []reference
	factoryAlias                        reference
	signature                           string
	requestPackage                      string
	interfaceMethods                    []string
	structFields                        map[string]reference
	funcType                            bool
	// Package-level storage this declaration mutates (directly or through
	// field, index and dereference chains). A certified unit consumer with
	// such a write can hand a callback to code the reference graph never sees.
	packageStateWrites map[string]bool
	// Plain function names this declaration calls in its own package. Used to
	// extend the package state write guard through same-package helper chains.
	// Entries are either a plain name ("save"), a resolved same-package method
	// ("helper.save"), or a wildcard for an unresolved receiver ("*.save").
	callees []string
	// Module-internal packages (other than the declaration's own) whose code
	// this declaration calls. A consumer handing a callback to such a helper
	// can have package state written where the same-package write guard never
	// looks, so unit-only certification must reject it (fail-closed).
	externalCalls               map[string]bool
	mayPromoteOptionalCallbacks bool
	assets                      []string
	test                        bool
	isFunc                      bool
	namedType                   bool
	acc, unit                   bool
	assertedTypes               []string
	privateTestFunc             bool
	sweeperAddress              string
	staticRegistration          bool
	// varInit marks a package-level variable (or blank) declaration with an
	// initialization expression. The initializer runs when the package is
	// imported regardless of the exported surface, so its references may hand
	// unexported values to importing packages.
	varInit           bool
	isConst           bool
	accountSiteAlias  reference
	accountSiteChecks []reference
	accountSiteCalls  []string
}

type snapshot struct {
	decls              map[string]*declaration
	files              map[string]bool
	assets             map[string]string
	hazards            map[string]string
	registrationIssues map[string]string
	registrations      map[string]map[string]string
	// registrationShapes fingerprints each ServicePackage literal with the
	// Category field dropped. Category only names a documentation group, so a
	// shape-equal edit selects the same resources and the same tests.
	registrationShapes map[string]string
	packages           map[string]string
	importers          map[string]map[string]bool
	accountSiteWrites  map[string]bool
}

type accScope struct {
	Packages                 map[string][]string `json:"packages"`
	ResourceFiles            []string            `json:"resourceFiles"`
	Reasons                  map[string][]string `json:"reasons"`
	Blocked                  []string            `json:"blocked"`
	UnverifiedCoverage       []string            `json:"unverifiedCoverage,omitempty"`
	UnreferencedDeclarations []string            `json:"unreferencedDeclarations,omitempty"`
	AccOnlyBlockers          []string            `json:"accOnlyBlockers,omitempty"`
	CoverageBlockers         []string            `json:"coverageBlockers"`
	LayoutIssues             []layoutIssue       `json:"layoutIssues,omitempty"`
	FullPackages             map[string][]string `json:"fullPackages,omitempty"`
	InternationalCases       map[string][]string `json:"internationalCases,omitempty"`
}

func command(args ...string) ([]byte, error) {
	return exec.Command("git", args...).Output()
}

func nodeText(fset *token.FileSet, node ast.Node) string {
	var b bytes.Buffer
	_ = format.Node(&b, fset, node)
	return b.String()
}

func receiverName(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return receiverName(x.X)
	case *ast.IndexExpr:
		return receiverName(x.X)
	case *ast.IndexListExpr:
		return receiverName(x.X)
	}
	return ""
}

func typeReference(expr ast.Expr, pkg string, imports map[string]string) reference {
	switch x := expr.(type) {
	case *ast.Ident:
		return reference{pkg: pkg, name: x.Name}
	case *ast.StarExpr:
		ref := typeReference(x.X, pkg, imports)
		ref.pointer = true
		return ref
	case *ast.SelectorExpr:
		if alias, ok := x.X.(*ast.Ident); ok {
			if imported := imports[alias.Name]; imported != "" {
				return reference{pkg: strings.TrimPrefix(imported, module), name: x.Sel.Name}
			}
		}
	case *ast.ArrayType:
		// Member selection is only possible on the element of a slice or
		// array value, reached through a range variable or index, so the
		// useful reference for a slice type is its element type.
		return typeReference(x.Elt, pkg, imports)
	case *ast.MapType:
		// Same element-of reasoning: only the value type's members can be
		// selected through a map iteration or index.
		return typeReference(x.Value, pkg, imports)
	}
	return reference{}
}

func assignedType(values []ast.Expr, index int, pkg string, imports map[string]string, depth int) reference {
	if len(values) == 1 && index > 0 {
		if rng, ok := values[0].(*ast.UnaryExpr); ok && rng.Op == token.RANGE {
			// for _, v := range xs binds v to the element type of xs. The
			// collection's own reference is what valueType derives (a typed
			// local, a member chain, or a factory result), so element-of
			// semantics propagate through the range variable.
			return valueType(rng.X, pkg, imports, depth+1)
		}
		ref := valueType(values[0], pkg, imports, depth+1)
		if ref.factory {
			ref.resultIndex = index
			return ref
		}
		return reference{}
	}
	if index < len(values) {
		return valueType(values[index], pkg, imports, depth+1)
	}
	return reference{}
}

func configureInterface(ref reference) bool {
	return ref.pkg == framework+"resource" && ref.name == "ResourceWithConfigure" ||
		ref.pkg == framework+"datasource" && ref.name == "DataSourceWithConfigure"
}

func frameworkRequestMethod(ref reference) bool {
	typ := reference{pkg: ref.pkg, name: ref.receiver}
	if ref.name == "Configure" {
		return configureInterface(typ)
	}
	return ref.name == "Schema" && (typ.pkg == framework+"resource" && typ.name == "Resource" ||
		typ.pkg == framework+"datasource" && typ.name == "DataSource" || typ.pkg == framework+"provider" && typ.name == "Provider")
}

func valueType(expr ast.Expr, pkg string, imports map[string]string, depth int) reference {
	if depth > 8 {
		return reference{}
	}
	switch x := expr.(type) {
	case *ast.CompositeLit:
		return typeReference(x.Type, pkg, imports)
	case *ast.TypeAssertExpr:
		typ := typeReference(x.Type, pkg, imports)
		// The asserted type is the value's static type whether the operand is
		// an interface holding a pointer or a struct value; a named type is
		// all the member resolution needs.
		if typ.name != "" || configureInterface(typ) {
			return typ
		}
	case *ast.ParenExpr:
		return valueType(x.X, pkg, imports, depth+1)
	case *ast.UnaryExpr:
		return valueType(x.X, pkg, imports, depth+1)
	case *ast.CallExpr:
		switch fn := x.Fun.(type) {
		case *ast.Ident:
			if fn.Obj != nil {
				switch fn.Obj.Decl.(type) {
				case *ast.FuncDecl, *ast.ValueSpec:
				default:
					return reference{}
				}
			}
			if fn.Obj == nil && (fn.Name == "new" || fn.Name == "make") && len(x.Args) >= 1 {
				return typeReference(x.Args[0], pkg, imports)
			}
			return reference{pkg: pkg, name: fn.Name, factory: true}
		case *ast.SelectorExpr:
			if fn.Sel.Name == "RootModule" && len(x.Args) == 0 {
				state := valueType(fn.X, pkg, imports, depth+1)
				if !state.factory && state.field == "" && state.name == "State" && (state.pkg == "github.com/hashicorp/terraform-plugin-testing/terraform" ||
					state.pkg == "github.com/hashicorp/terraform-plugin-sdk/v2/terraform") {
					return reference{pkg: state.pkg, name: "ModuleState"}
				}
			}
			if alias, ok := fn.X.(*ast.Ident); ok && alias.Obj == nil {
				if imported := imports[alias.Name]; imported != "" {
					if strings.HasPrefix(imported, module+"alicloud/") {
						return reference{pkg: strings.TrimPrefix(imported, module), name: fn.Sel.Name, factory: true}
					}
					// A package-qualified call into another module returns a
					// value of that module's types: no declaration in this
					// repository can provide its members, so carrying the
					// external path keeps member references out of the
					// same-named-method fan-out.
					return reference{pkg: imported, name: fn.Sel.Name}
				}
			}
			// A method call resolves its result through the receiver's type.
			if receiver := valueType(fn.X, pkg, imports, depth+1); receiver.name != "" && receiver.field == "" {
				if !inModule(receiver.pkg) && !receiver.factory {
					// The receiver's type is declared in another module, so
					// the method, its result and the result's members all
					// live there too; the external package name is enough to
					// keep downstream member references out of repo fan-out.
					return reference{pkg: receiver.pkg, name: fn.Sel.Name}
				}
				if receiver.factory || inModule(receiver.pkg) {
					// Index the method under <pkg>:<Receiver>.<Method> so the
					// factory block resolves the method declaration and its
					// declared result types. A factory-named receiver
					// (svc := NewSvc(...)) is resolved in two steps there.
					return reference{pkg: receiver.pkg, name: receiver.name + "." + fn.Sel.Name, factory: true}
				}
			}
		}
	case *ast.IndexExpr:
		// specs[i].Member selects a member of the indexed element, so the
		// useful reference is the one carried by the indexed value itself.
		return valueType(x.X, pkg, imports, depth+1)
	case *ast.SelectorExpr:
		target := valueType(x.X, pkg, imports, depth+1)
		if !target.factory && target.name != "" {
			// Keep the first hop's field marker: the receiver for the outer
			// member is reached through it, and reverseGraph resolves that
			// marker against the root type (external chains are cleared there
			// by the foreign-type guard, in-module ones re-resolved through
			// the field's declared type).
			if target.field == "" {
				target.field = x.Sel.Name
			}
			return target
		}
		if target.factory {
			// A member selected on a factory result: keep the factory
			// identity so reverseGraph resolves the result type first, and
			// mark the FIRST selected member so the field rules can then
			// resolve or clear it through that type. Deeper chains
			// (object.Fields.Items) keep the same first marker: the chain
			// stays rooted at the factory, and re-resolving an intermediate
			// step against unrelated same-named declarations would lose the
			// root. valueType never sees a call position (call selectors go
			// through the CallExpr branches), so this marker cannot corrupt
			// method-call receivers.
			if target.field == "" {
				target.field = x.Sel.Name
			}
			return target
		}
	case *ast.Ident:
		if x.Obj != nil {
			switch decl := x.Obj.Decl.(type) {
			case *ast.Field:
				return typeReference(decl.Type, pkg, imports)
			case *ast.ValueSpec:
				if decl.Type != nil {
					return typeReference(decl.Type, pkg, imports)
				}
				for i, name := range decl.Names {
					if name.Name == x.Name {
						return assignedType(decl.Values, i, pkg, imports, depth)
					}
				}
			case *ast.AssignStmt:
				for i, name := range decl.Lhs {
					if id, ok := name.(*ast.Ident); ok && id.Name == x.Name {
						return assignedType(decl.Rhs, i, pkg, imports, depth)
					}
				}
			}
		}
	}
	return reference{}
}

// Read the static registration slices and leave other ServicePackage logic in
// the declaration fingerprint so mixed edits cannot pass as mapping-only changes.
func normalizeRegistration(fn *ast.FuncDecl, imports map[string]string) (map[string]string, string, bool) {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return nil, "return expression", false
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, "return expression", false
	}
	body, ok := ret.Results[0].(*ast.CompositeLit)
	if !ok {
		return nil, "return expression", false
	}
	mappings := map[string]string{}
	var remaining []ast.Expr
	var seenName, seenCategory bool
	staticMetadata := true
	for _, entry := range body.Elts {
		field, ok := entry.(*ast.KeyValueExpr)
		if !ok {
			return nil, "return expression", false
		}
		kind := receiverName(field.Key)
		switch kind {
		case "Resources", "SDKResources", "DataSources", "SDKDataSources", "EphemeralResources", "Actions", "ListResources":
		default:
			// Keep all metadata in the fingerprint, even when a new package
			// cannot be classified as static.
			lit, ok := field.Value.(*ast.BasicLit)
			switch {
			case !ok || lit.Kind != token.STRING:
				staticMetadata = false
			case kind == "Name" && !seenName:
				seenName = true
			case kind == "Category" && !seenCategory:
				seenCategory = true
			default:
				staticMetadata = false
			}
			remaining = append(remaining, entry)
			continue
		}
		list, ok := field.Value.(*ast.CompositeLit)
		if !ok {
			return nil, kind, false
		}
		slice, ok := list.Type.(*ast.ArrayType)
		if !ok || slice.Len != nil {
			return nil, kind, false
		}
		elem, ok := slice.Elt.(*ast.SelectorExpr)
		owner, qualified := body.Type.(*ast.SelectorExpr)
		if !ok || !qualified || owner.Sel.Name != "ServicePackage" || receiverName(elem.X) != receiverName(owner.X) || elem.Sel.Name != strings.TrimSuffix(kind, "s") {
			return nil, kind, false
		}
		for _, element := range list.Elts {
			item, ok := element.(*ast.CompositeLit)
			if !ok || item.Type != nil || len(item.Elts) != 2 {
				return nil, kind, false
			}
			var name, factory string
			for _, attr := range item.Elts {
				pair, ok := attr.(*ast.KeyValueExpr)
				if !ok {
					return nil, kind, false
				}
				switch receiverName(pair.Key) {
				case "TypeName":
					if lit, ok := pair.Value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						name, _ = strconv.Unquote(lit.Value)
					}
				case "Factory":
					if ident, ok := pair.Value.(*ast.Ident); ok {
						factory = ident.Name
					}
				}
			}
			key := kind + ":" + name
			if name == "" || factory == "" || mappings[key] != "" {
				return nil, kind, false
			}
			mappings[key] = factory
		}
	}
	body.Elts = remaining
	// A new ServicePackage has no previous fingerprint. Admit it only when the
	// factory mappings, a literal product name and, when present, a single literal
	// documentation Category account for the entire body. Category only groups
	// documentation pages and selects no AccTest.
	owner, ok := body.Type.(*ast.SelectorExpr)
	static := len(mappings) > 0 && staticMetadata && seenName && ok &&
		imports[receiverName(owner.X)] == module+"alicloud/provider/conns"
	return mappings, "", static
}

// registrationShape fingerprints a ServicePackage literal with the Category field
// removed. A Category-only edit leaves the fingerprint intact, so it cannot change
// which resources, and therefore which AccTests, a registration selects.
// imports binds every alias to its import path, so retargeting an alias is a new
// shape even though the rendered text stays the same.
func registrationShape(fn *ast.FuncDecl, imports map[string]string) string {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return ""
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return ""
	}
	body, ok := ret.Results[0].(*ast.CompositeLit)
	if !ok {
		return ""
	}
	shape := &ast.CompositeLit{Type: body.Type}
	for _, entry := range body.Elts {
		if field, ok := entry.(*ast.KeyValueExpr); ok && receiverName(field.Key) == "Category" {
			continue
		}
		shape.Elts = append(shape.Elts, entry)
	}
	var b strings.Builder
	if !writeShape(&b, shape, imports) {
		return ""
	}
	return b.String()
}

// writeShape renders literal structure without positions: gofmt realigns columns
// around a new field, and that whitespace must not read as a semantic edit.
// Package aliases carry their import path so a rebinding cannot hide behind
// unchanged text. Unknown nodes fail closed so the caller keeps the
// manual-review blocker.
func writeShape(b *strings.Builder, node ast.Node, imports map[string]string) bool {
	switch x := node.(type) {
	case *ast.CompositeLit:
		if x.Type != nil && !writeShape(b, x.Type, imports) {
			return false
		}
		b.WriteByte('{')
		for i, element := range x.Elts {
			if i > 0 {
				b.WriteByte(',')
			}
			if !writeShape(b, element, imports) {
				return false
			}
		}
		b.WriteByte('}')
	case *ast.KeyValueExpr:
		if !writeShape(b, x.Key, imports) {
			return false
		}
		b.WriteByte(':')
		return writeShape(b, x.Value, imports)
	case *ast.BasicLit:
		b.WriteString(x.Value)
	case *ast.Ident:
		b.WriteString(x.Name)
		if path := imports[x.Name]; path != "" {
			b.WriteByte('@')
			b.WriteString(path)
		}
	case *ast.SelectorExpr:
		if !writeShape(b, x.X, imports) {
			return false
		}
		b.WriteByte('.')
		b.WriteString(x.Sel.Name)
	case *ast.ArrayType:
		if x.Len != nil {
			return false // [N]T and []T select differently; keep the manual-review blocker.
		}
		b.WriteString("[]")
		return writeShape(b, x.Elt, imports)
	case *ast.IndexExpr:
		// f[T](xs) is a call on an index expression, so the bracket text keeps type
		// arguments, and every other index, inside the fingerprint.
		if !writeShape(b, x.X, imports) {
			return false
		}
		b.WriteByte('[')
		if !writeShape(b, x.Index, imports) {
			return false
		}
		b.WriteByte(']')
	case *ast.IndexListExpr:
		if !writeShape(b, x.X, imports) {
			return false
		}
		b.WriteByte('[')
		for i, index := range x.Indices {
			if i > 0 {
				b.WriteByte(',')
			}
			if !writeShape(b, index, imports) {
				return false
			}
		}
		b.WriteByte(']')
	case *ast.CallExpr:
		if !writeShape(b, x.Fun, imports) {
			return false
		}
		b.WriteByte('(')
		for i, arg := range x.Args {
			if i > 0 {
				b.WriteByte(',')
			}
			if !writeShape(b, arg, imports) {
				return false
			}
		}
		if x.Ellipsis.IsValid() {
			b.WriteString("...") // f(xs...) spreads a slice; f(xs) passes it whole.
		}
		b.WriteByte(')')
	case *ast.UnaryExpr:
		b.WriteString(x.Op.String())
		return writeShape(b, x.X, imports)
	case *ast.StarExpr:
		b.WriteByte('*')
		return writeShape(b, x.X, imports)
	default:
		return false
	}
	return true
}

// Match direct SDK assertions on literal addresses only. A match is a repair hint, never coverage.
func checkedType(call *ast.CallExpr, imports map[string]string) string {
	fn, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg := imports[receiverName(fn.X)]
	if pkg != "github.com/hashicorp/terraform-plugin-testing/helper/resource" && pkg != "github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource" {
		return ""
	}
	switch fn.Sel.Name {
	case "TestCheckResourceAttr", "TestCheckResourceAttrSet", "TestCheckResourceAttrPair", "TestMatchResourceAttr":
	default:
		return ""
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	addr, _ := strconv.Unquote(lit.Value)
	parts := strings.Split(addr, ".")
	if len(parts) == 3 && parts[0] == "data" {
		return "data." + parts[1]
	}
	if len(parts) == 2 {
		return parts[0]
	}
	return ""
}

func methodSignature(fset *token.FileSet, fn *ast.FuncType) string {
	var parts []string
	for _, fields := range []*ast.FieldList{fn.Params, fn.Results} {
		var types []string
		if fields != nil {
			for _, f := range fields.List {
				for count := max(1, len(f.Names)); count > 0; count-- {
					types = append(types, nodeText(fset, f.Type))
				}
			}
		}
		parts = append(parts, "("+strings.Join(types, ",")+")")
	}
	return strings.Join(parts, "")
}

func stringLiteralValue(expr ast.Expr, depth int) string {
	if depth > 8 {
		return ""
	}
	switch x := expr.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			value, _ := strconv.Unquote(x.Value)
			return value
		}
	case *ast.Ident:
		if x.Obj == nil {
			return ""
		}
		switch decl := x.Obj.Decl.(type) {
		case *ast.ValueSpec:
			for i, name := range decl.Names {
				if name.Name == x.Name && i < len(decl.Values) {
					return stringLiteralValue(decl.Values[i], depth+1)
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range decl.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Name == x.Name && i < len(decl.Rhs) {
					return stringLiteralValue(decl.Rhs[i], depth+1)
				}
			}
		}
	}
	return ""
}

func acctestSymbol(expr ast.Expr, imports map[string]string) string {
	selector, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if alias, ok := selector.X.(*ast.Ident); ok && alias.Obj == nil && imports[alias.Name] == module+acctestPackage {
		return selector.Sel.Name
	}
	return ""
}

func localFunctionName(expr ast.Expr) string {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if ok && (ident.Obj == nil || ident.Obj.Kind == ast.Fun) {
		return ident.Name
	}
	return ""
}

func packageValueName(expr ast.Expr, top map[ast.Node]bool) string {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || ident.Name == "_" {
		return ""
	}
	if ident.Obj == nil {
		return ident.Name
	}
	if decl, ok := ident.Obj.Decl.(*ast.ValueSpec); ok && top[decl] {
		return ident.Name
	}
	return ""
}

// packageStorageName reports the package-level value at the root of a mutated
// expression, following field, index and dereference chains: writing through
// any of those shapes mutates state the whole package can observe.
func packageStorageName(expr ast.Expr, top map[ast.Node]bool) string {
	for {
		switch x := ast.Unparen(expr).(type) {
		case *ast.SelectorExpr:
			expr = x.X
		case *ast.IndexExpr:
			expr = x.X
		case *ast.StarExpr:
			expr = x.X
		default:
			return packageValueName(ast.Unparen(expr), top)
		}
	}
}

func accountSiteValue(expr ast.Expr, pkg string, imports map[string]string, top map[ast.Node]bool, depth int) reference {
	if depth > 8 {
		return reference{}
	}
	if name := acctestSymbol(expr, imports); name != "" {
		return reference{pkg: acctestPackage, name: name}
	}
	if name := packageValueName(expr, top); name != "" {
		return reference{pkg: pkg, name: name}
	}
	switch value := ast.Unparen(expr).(type) {
	case *ast.Ident:
		if value.Obj == nil {
			return reference{}
		}
		if spec, ok := value.Obj.Decl.(*ast.ValueSpec); ok && value.Obj.Kind == ast.Con {
			for i, name := range spec.Names {
				if name.Name == value.Name && i < len(spec.Values) {
					return accountSiteValue(spec.Values[i], pkg, imports, top, depth+1)
				}
			}
		}
	case *ast.CallExpr:
		local, ok := ast.Unparen(value.Fun).(*ast.Ident)
		localType := ok && local.Name == "AccountSite" && local.Obj != nil && local.Obj.Kind == ast.Typ
		if len(value.Args) == 1 && (localType || acctestSymbol(value.Fun, imports) == "AccountSite") {
			return accountSiteValue(value.Args[0], pkg, imports, top, depth+1)
		}
	case *ast.BasicLit:
		site, _ := strconv.Unquote(value.Value)
		switch site {
		case "Domestic":
			return reference{pkg: acctestPackage, name: "DomesticSite"}
		case "International":
			return reference{pkg: acctestPackage, name: "IntlSite"}
		}
	}
	return reference{}
}

func accountSiteFromCheck(call *ast.CallExpr, pkg string, imports map[string]string, top map[ast.Node]bool) (reference, bool) {
	// The legacy local wrapper forwards the site argument to the shared check.
	if acctestSymbol(call.Fun, imports) != "PreCheckWithAccountSiteType" &&
		localFunctionName(call.Fun) != "testAccPreCheckWithAccountSiteType" {
		return reference{}, false
	}
	if len(call.Args) != 2 {
		return reference{}, true
	}
	return accountSiteValue(call.Args[1], pkg, imports, top, 0), true
}

func resolveAccountSite(site reference, symbols map[string][]*declaration, writes map[string]bool) string {
	seen := map[string]bool{}
	for site.pkg != acctestPackage {
		key := site.pkg + "::" + site.name
		aliases := symbols[key]
		if site.name == "" || seen[key] || writes[key] || len(aliases) != 1 {
			return unresolvedAccountSite
		}
		seen[key] = true
		site = aliases[0].accountSiteAlias
	}
	switch site.name {
	case "DomesticSite":
		return "domestic"
	case "IntlSite":
		return "intl"
	default:
		return unresolvedAccountSite
	}
}

func plannedAccountSite(test *declaration, symbols map[string][]*declaration, writes map[string]bool) string {
	seen := map[*declaration]bool{}
	pending := []*declaration{test}
	site := ""
	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen[current] {
			continue
		}
		seen[current] = true
		for _, check := range current.accountSiteChecks {
			declared := resolveAccountSite(check, symbols, writes)
			if declared == unresolvedAccountSite || (site != "" && declared != site) {
				return unresolvedAccountSite
			}
			site = declared
		}
		for _, name := range current.accountSiteCalls {
			for _, called := range symbols[current.pkg+"::"+name] {
				if called.isFunc && !seen[called] {
					pending = append(pending, called)
				}
			}
		}
	}
	return site
}

func returnedServiceType(expr ast.Expr, pkg string, imports map[string]string, depth int) reference {
	if depth > 8 {
		return reference{}
	}
	switch x := expr.(type) {
	case *ast.FuncLit:
		if x.Body == nil {
			return reference{}
		}
		var found reference
		valid := true
		ast.Inspect(x.Body, func(n ast.Node) bool {
			if !valid || n == nil {
				return false
			}
			if _, nested := n.(*ast.FuncLit); nested {
				return false
			}
			ret, ok := n.(*ast.ReturnStmt)
			if !ok {
				return true
			}
			if len(ret.Results) != 1 {
				valid = false
				return false
			}
			ref := valueType(ret.Results[0], pkg, imports, depth+1)
			if ref.name == "" {
				valid = false
				return false
			}
			if found.name != "" && found != ref {
				valid = false
				return false
			}
			found = ref
			return false
		})
		if valid {
			return found
		}
	case *ast.Ident:
		if x.Obj == nil {
			return reference{}
		}
		switch decl := x.Obj.Decl.(type) {
		case *ast.ValueSpec:
			for i, name := range decl.Names {
				if name.Name == x.Name && i < len(decl.Values) {
					return returnedServiceType(decl.Values[i], pkg, imports, depth+1)
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range decl.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Name == x.Name && i < len(decl.Rhs) {
					return returnedServiceType(decl.Rhs[i], pkg, imports, depth+1)
				}
			}
		}
	}
	return reference{}
}

func describeMethodForResourceID(resourceID string) string {
	start := strings.Index(resourceID, "alicloud_")
	if start < 0 {
		return ""
	}
	start += len("alicloud_")
	dot := strings.Index(resourceID[start:], ".")
	if dot <= 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Describe")
	for _, part := range strings.Split(resourceID[start:start+dot], "_") {
		if len(part) > 0 {
			b.WriteString(strings.ToUpper(part[:1]))
			b.WriteString(part[1:])
		}
	}
	return b.String()
}

func isStringSliceLiteral(expr ast.Expr) bool {
	list, ok := expr.(*ast.CompositeLit)
	if !ok {
		return false
	}
	slice, ok := list.Type.(*ast.ArrayType)
	if !ok || slice.Len != nil {
		return false
	}
	elt, ok := slice.Elt.(*ast.Ident)
	if !ok || elt.Name != "string" {
		return false
	}
	for _, item := range list.Elts {
		lit, ok := item.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return false
		}
	}
	return true
}

// A literal SDK sweeper registration only installs a callback for its named
// resource. Other initializer side effects must keep package-wide coverage.
func registeredSweeper(fn *ast.FuncDecl, imports map[string]string) string {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return ""
	}
	stmt, ok := fn.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return ""
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 2 {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "AddTestSweepers" {
		return ""
	}
	alias, ok := sel.X.(*ast.Ident)
	if !ok || alias.Obj != nil || (imports[alias.Name] != "github.com/hashicorp/terraform-plugin-testing/helper/resource" &&
		imports[alias.Name] != "github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource") {
		return ""
	}
	name, ok := call.Args[0].(*ast.BasicLit)
	if !ok || name.Kind != token.STRING {
		return ""
	}
	address, _ := strconv.Unquote(name.Value)
	ptr, ok := call.Args[1].(*ast.UnaryExpr)
	if !ok || ptr.Op != token.AND {
		return ""
	}
	spec, ok := ptr.X.(*ast.CompositeLit)
	if !ok || len(spec.Elts) < 2 || len(spec.Elts) > 3 {
		return ""
	}
	typ, ok := spec.Type.(*ast.SelectorExpr)
	if !ok || receiverName(typ.X) != alias.Name || typ.Sel.Name != "Sweeper" {
		return ""
	}
	hasName, hasCallback, hasDeps := false, false, false
	for _, elt := range spec.Elts {
		field, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return ""
		}
		switch receiverName(field.Key) {
		case "Name":
			lit, ok := field.Value.(*ast.BasicLit)
			if hasName || !ok || lit.Value != name.Value {
				return ""
			}
			hasName = true
		case "F":
			if _, ok := field.Value.(*ast.Ident); hasCallback || !ok {
				return ""
			}
			hasCallback = true
		case "Dependencies":
			if hasDeps || !isStringSliceLiteral(field.Value) {
				return ""
			}
			hasDeps = true
		default:
			return ""
		}
	}
	if hasName && hasCallback {
		return address
	}
	return ""
}

func parseSource(s *snapshot, file string, data []byte) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, data, 0)
	if err != nil {
		return err
	}
	pkg := path.Dir(file) + "#" + f.Name.Name
	if s.packages == nil {
		s.packages = map[string]string{}
	}
	s.packages[file] = f.Name.Name
	imports := map[string]string{}
	for _, imp := range f.Imports {
		value, _ := strconv.Unquote(imp.Path.Value)
		alias := path.Base(value)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		imports[alias] = value
		// A hyphenated path base (fc-go-sdk, aliyun-log-go-sdk) cannot be the
		// imported package's declared name: hyphens are invalid in Go
		// identifiers, so source referring to that package must qualify with
		// another name, conventionally the segment before the first hyphen
		// (fc-go-sdk -> fc). Register that short name too so type references
		// and calls through it resolve to the right import path; the alias
		// (when present) keeps priority and wins the registration above.
		if short, _, found := strings.Cut(alias, "-"); found && short != "" {
			if _, taken := imports[short]; !taken {
				imports[short] = value
			}
		}
		if strings.HasPrefix(value, module) {
			if s.importers == nil {
				s.importers = map[string]map[string]bool{}
			}
			dependency := strings.TrimPrefix(value, module)
			if s.importers[dependency] == nil {
				s.importers[dependency] = map[string]bool{}
			}
			s.importers[dependency][file] = true
		}
	}
	directives := ""
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimLeft(line, " \t")
		if strings.HasPrefix(line, "//go:") || strings.HasPrefix(line, "// +build ") {
			directives += line + "\n"
		}
	}
	for _, alias := range []string{".", "_"} {
		if imported := imports[alias]; imported != "" {
			directives += alias + ":" + imported + "\n"
		}
	}
	if s.hazards == nil {
		s.hazards = map[string]string{}
	}
	if directives != "" {
		s.hazards[file] = directives
	}
	top := map[ast.Node]bool{}
	for _, decl := range f.Decls {
		top[decl] = true
		if gen, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range gen.Specs {
				top[spec] = true
			}
		}
	}
	recordAccountSiteWrite := func(expr ast.Expr) {
		if name := packageValueName(expr, top); name != "" {
			if s.accountSiteWrites == nil {
				s.accountSiteWrites = map[string]bool{}
			}
			s.accountSiteWrites[pkg+"::"+name] = true
		}
	}
	recordPackageStateWrite := func(d *declaration, expr ast.Expr) {
		if name := packageStorageName(expr, top); name != "" {
			if d.packageStateWrites == nil {
				d.packageStateWrites = map[string]bool{}
			}
			d.packageStateWrites[pkg+"::"+name] = true
		}
	}
	initIndex := 0
	add := func(name, receiver string, node ast.Node) *declaration {
		key := name
		if receiver != "" {
			key = receiver + "." + name
		}
		if name == "init" && receiver == "" {
			key += "@" + strconv.Itoa(initIndex)
			initIndex++
		}
		d := &declaration{id: pkg + ":" + key + "@" + file, pkg: pkg, name: name, receiver: receiver,
			file: file, test: strings.HasSuffix(file, "_test.go")}
		var factory *ast.FuncType
		switch decl := node.(type) {
		case *ast.FuncDecl:
			d.isFunc = true
			if d.test && receiver == "" && name == "init" {
				d.sweeperAddress = registeredSweeper(decl, imports)
			}
			// Method result types feed result-flow resolution
			// (obj, err := svc.DescribeX()): the method declaration is the
			// only place its return type is recorded.
			factory = decl.Type
			d.privateTestFunc = d.test && decl.Recv == nil && decl.Body != nil &&
				!ast.IsExported(name) && name != "init" && name != "_"
			if receiver != "" {
				d.signature = methodSignature(fset, decl.Type)
				if (name == "Configure" || name == "Schema") && len(decl.Type.Params.List) == 3 {
					req := typeReference(decl.Type.Params.List[1].Type, pkg, imports)
					if req.name == name+"Request" && strings.HasPrefix(req.pkg, framework) {
						d.requestPackage = req.pkg
					}
				}
			}
		case *ast.TypeSpec:
			d.namedType = !decl.Assign.IsValid()
			switch typ := decl.Type.(type) {
			case *ast.InterfaceType:
				d.interfaceMethods = []string{}
				for _, field := range typ.Methods.List {
					if fn, ok := field.Type.(*ast.FuncType); ok && len(field.Names) == 1 {
						d.interfaceMethods = append(d.interfaceMethods, field.Names[0].Name+methodSignature(fset, fn))
					} else if embedded, ok := field.Type.(*ast.Ident); ok {
						d.interfaceMethods = append(d.interfaceMethods, "@"+embedded.Name)
					} else {
						d.interfaceMethods = nil
						break
					}
				}
			case *ast.StructType:
				d.structFields = map[string]reference{}
				for _, field := range typ.Fields.List {
					// Embedding the base Framework Provider promotes only its required methods.
					if len(field.Names) == 0 {
						embed := typeReference(field.Type, pkg, imports)
						if embed.pkg != framework+"provider" || embed.name != "Provider" {
							d.mayPromoteOptionalCallbacks = true
						}
					}
					for _, name := range field.Names {
						d.structFields[name.Name] = typeReference(field.Type, pkg, imports)
					}
				}
			case *ast.FuncType:
				// A named function type can carry methods (e.g. a plancheck.PlanCheck
				// callback). Values of it exist only where the type name appears, so
				// its construction sites are traceable like struct receivers.
				d.funcType = true
			}
		case *ast.ValueSpec:
			// A package-level initializer runs on import even when nothing
			// exported references it (e.g. var _ = register(&priv{})).
			d.varInit = len(decl.Values) > 0
			for i, ident := range decl.Names {
				if ident.Name == name && i < len(decl.Values) {
					d.accountSiteAlias = accountSiteValue(decl.Values[i], pkg, imports, top, 0)
					switch val := decl.Values[i].(type) {
					case *ast.FuncLit:
						factory = val.Type
					case *ast.SelectorExpr:
						if alias, ok := val.X.(*ast.Ident); ok && alias.Obj == nil {
							if imported := imports[alias.Name]; strings.HasPrefix(imported, module+"alicloud") {
								d.factoryAlias = reference{pkg: strings.TrimPrefix(imported, module), name: val.Sel.Name}
							}
						}
					case *ast.Ident:
						if val.Obj == nil || top[val.Obj.Decl.(ast.Node)] {
							d.factoryAlias = reference{pkg: pkg, name: val.Name}
						}
					}
				}
			}
		}
		if factory != nil && factory.Results != nil {
			for _, field := range factory.Results.List {
				for i := 0; i < max(1, len(field.Names)); i++ {
					d.results = append(d.results, typeReference(field.Type, pkg, imports))
				}
			}
		}
		if fn, ok := node.(*ast.FuncDecl); ok && d.test && fn.Recv == nil && fn.Type.Results == nil && fn.Type.Params.NumFields() == 1 {
			// Include candidate AccTests for runner validation. Unit-only evidence must
			// match go test discovery, which accepts *T and *pkg.T, not an arbitrary alias.
			d.acc = strings.HasPrefix(name, "TestAcc")
			if suffix, test := strings.CutPrefix(name, "Test"); test && !d.acc && fn.Type.TypeParams.NumFields() == 0 {
				first, _ := utf8.DecodeRuneInString(suffix)
				if pointer, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr); ok && !unicode.IsLower(first) {
					switch typ := pointer.X.(type) {
					case *ast.Ident:
						d.unit = typ.Name == "T"
					case *ast.SelectorExpr:
						d.unit = typ.Sel.Name == "T"
					}
				}
			}
		}
		usedImports := map[string]string{}
		// Call-position selectors: the parent CallExpr is visited before its
		// Fun child, so marking them here lets the SelectorExpr case
		// distinguish a method invocation from a field read on the same shape.
		callFun := map[ast.Node]bool{}
		var visit func(ast.Node) bool
		visit = func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if ident, ok := x.X.(*ast.Ident); ok {
					if imported, found := imports[ident.Name]; found {
						usedImports[ident.Name] = imported
						if strings.HasPrefix(imported, module+"alicloud") {
							d.refs = append(d.refs, reference{pkg: strings.TrimPrefix(imported, module), name: x.Sel.Name})
						}
						return false
					}
				}
				target := valueType(x.X, pkg, imports, 0)
				if x.Sel.Name != "Configure" && configureInterface(target) {
					target = reference{}
				}
				if target.factory && target.field == "" && !callFun[x] {
					// Field position on a factory result: mark the member so
					// reverseGraph resolves the factory first and then the
					// member through the declared result type. Call positions
					// keep field empty — they are method invocations resolved
					// through the receiver, not through a struct field.
					target.field = x.Sel.Name
				}
				if target.name == "" {
					target.pkg = pkg
				}
				d.refs = append(d.refs, reference{pkg: target.pkg, name: x.Sel.Name,
					receiver: target.name, method: true, factory: target.factory, resultIndex: target.resultIndex, field: target.field, line: fset.Position(x.Sel.Pos()).Line})
				// A chained receiver can contain calls with their own dependencies.
				// Visit only X: Sel names a member, not a package-level declaration.
				ast.Inspect(x.X, visit)
				return false
			case *ast.Ident:
				if x.Obj == nil || top[x.Obj.Decl.(ast.Node)] {
					d.refs = append(d.refs, reference{pkg: pkg, name: x.Name})
					if imported := imports["."]; x.Obj == nil && strings.HasPrefix(imported, module+"alicloud") {
						d.refs = append(d.refs, reference{pkg: strings.TrimPrefix(imported, module), name: x.Name})
					}
				}
			case *ast.BasicLit:
				if x.Kind == token.STRING {
					value, _ := strconv.Unquote(x.Value)
					d.assets = append(d.assets, path.Clean(path.Join(path.Dir(file), value)))
				}
			case *ast.AssignStmt:
				if x.Tok != token.DEFINE {
					for _, lhs := range x.Lhs {
						recordAccountSiteWrite(lhs)
						recordPackageStateWrite(d, lhs)
					}
				}
			case *ast.RangeStmt:
				if x.Tok == token.ASSIGN {
					recordAccountSiteWrite(x.Key)
					recordAccountSiteWrite(x.Value)
					recordPackageStateWrite(d, x.Key)
					recordPackageStateWrite(d, x.Value)
				}
			case *ast.UnaryExpr:
				if x.Op == token.AND {
					recordAccountSiteWrite(x.X)
					recordPackageStateWrite(d, x.X)
				}
			case *ast.KeyValueExpr:
				if key, ok := x.Key.(*ast.Ident); d.isFunc && ok && key.Name == "PreCheck" {
					if name := localFunctionName(x.Value); name != "" {
						d.accountSiteCalls = append(d.accountSiteCalls, name)
					}
				}
			case *ast.CallExpr:
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
					callFun[sel] = true
				}
				// Calls to plain same-package functions and function values are the
				// channel through which a consumer can delegate a package state write.
				if fn, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
					d.callees = append(d.callees, fn.Name)
					// A dot import re-exports another module package's names as plain
					// identifiers; such a call is cross-package even without a selector.
					if fn.Obj == nil {
						if imported := imports["."]; strings.HasPrefix(imported, module+"alicloud") {
							if d.externalCalls == nil {
								d.externalCalls = map[string]bool{}
							}
							d.externalCalls[strings.TrimPrefix(imported, module)] = true
						}
					}
				} else if fn, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
					// Method calls delegate the same way: record the callee so the
					// state write guard can follow helper-struct methods, and refuse
					// unit-only certification when the target is another module
					// package whose own state the callback may reach.
					if alias, ok := fn.X.(*ast.Ident); ok && alias.Obj == nil && imports[alias.Name] != "" {
						// Import-qualified call. Only another module package can host
						// package state the callback reaches; framework and std calls
						// cannot write module state on their own. A package can never
						// import itself, so a module-internal import is always another
						// package (including a _test file importing its sibling).
						if imported := imports[alias.Name]; strings.HasPrefix(imported, module+"alicloud") {
							if d.externalCalls == nil {
								d.externalCalls = map[string]bool{}
							}
							d.externalCalls[strings.TrimPrefix(imported, module)] = true
						}
					} else {
						target := valueType(fn.X, pkg, imports, 0)
						if configureInterface(target) {
							target = reference{}
						}
						if strings.HasPrefix(target.pkg, "alicloud") && !strings.Contains(target.pkg, "#") && target.pkg != pkg {
							// The receiver type lives in another module package; its
							// methods may write that package's state.
							if d.externalCalls == nil {
								d.externalCalls = map[string]bool{}
							}
							d.externalCalls[target.pkg] = true
						} else if target.factory || target.field != "" || target.resultIndex > 0 || target.name == "" {
							// Receiver type not statically known (factory result,
							// field selection, unresolved cross-file name): match any
							// method of that name in the caller's package.
							d.callees = append(d.callees, "*."+fn.Sel.Name)
						} else {
							// Same-package receiver: record the declared type name.
							d.callees = append(d.callees, target.name+"."+fn.Sel.Name)
						}
					}
				}
				if d.isFunc {
					if site, ok := accountSiteFromCheck(x, pkg, imports, top); ok {
						d.accountSiteChecks = append(d.accountSiteChecks, site)
					} else if name := localFunctionName(x.Fun); name != "" {
						d.accountSiteCalls = append(d.accountSiteCalls, name)
					}
				}
				if d.acc && len(x.Args) > 0 {
					if address := checkedType(x, imports); address != "" {
						d.assertedTypes = append(d.assertedTypes, address)
					}
				}
				if fn, ok := x.Fun.(*ast.SelectorExpr); ok && len(x.Args) == 1 && d.test {
					if alias, ok := fn.X.(*ast.Ident); ok && alias.Obj == nil && imports[alias.Name] == framework+"providerserver" {
						switch fn.Sel.Name {
						case "NewProtocol5", "NewProtocol6", "NewProtocol5WithError", "NewProtocol6WithError":
							provider := valueType(x.Args[0], pkg, imports, 0)
							addCallback := func(method string, optional bool) {
								d.refs = append(d.refs, reference{pkg: provider.pkg, name: method,
									receiver: provider.name, method: true, optionalCallback: optional, factory: provider.factory, field: provider.field,
									resultIndex: provider.resultIndex, line: fset.Position(fn.Pos()).Line})
							}
							for _, method := range []string{"Metadata", "Schema", "Configure", "Resources", "DataSources"} {
								addCallback(method, false)
							}
							for _, method := range []string{"Actions", "ConfigValidators", "EphemeralResources", "Functions", "ListResources", "MetaSchema", "StateStores", "ValidateConfig"} {
								addCallback(method, true)
							}
						}
					}
					switch fn.Sel.Name {
					case "NewServer", "NewTLSServer", "NewUnstartedServer":
						if alias, ok := fn.X.(*ast.Ident); ok && alias.Obj == nil && imports[alias.Name] == "net/http/httptest" {
							handler := valueType(x.Args[0], pkg, imports, 0)
							if handler.name != "" {
								// httptest accepts http.Handler and invokes ServeHTTP through the interface.
								d.refs = append(d.refs, reference{pkg: handler.pkg, name: "ServeHTTP",
									receiver: handler.name, method: true, factory: handler.factory,
									field: handler.field, resultIndex: handler.resultIndex, line: fset.Position(fn.Pos()).Line})
							}
						}
					}
				}
				if d.test {
					callee := ""
					switch fn := x.Fun.(type) {
					case *ast.Ident:
						if fn.Name == "resourceCheckInitWithDescribeMethod" || fn.Name == "resourceCheckInit" {
							callee = fn.Name
						}
					case *ast.SelectorExpr:
						if alias, ok := fn.X.(*ast.Ident); ok && alias.Obj == nil && imports[alias.Name] == module+"alicloud/acctest" {
							if fn.Sel.Name == "ResourceCheckInitWithDescribeMethod" || fn.Sel.Name == "ResourceCheckInit" {
								callee = fn.Sel.Name
							}
						}
					}
					method := ""
					if (callee == "resourceCheckInitWithDescribeMethod" || callee == "ResourceCheckInitWithDescribeMethod") && len(x.Args) >= 4 {
						method = stringLiteralValue(x.Args[3], 0)
					} else if (callee == "resourceCheckInit" || callee == "ResourceCheckInit") && len(x.Args) >= 3 {
						method = describeMethodForResourceID(stringLiteralValue(x.Args[0], 0))
					}
					if method != "" {
						svc := returnedServiceType(x.Args[2], pkg, imports, 0)
						if svc.name != "" {
							if svc.pkg == "" {
								svc.pkg = pkg
							}
							d.refs = append(d.refs, reference{pkg: svc.pkg, name: method,
								receiver: svc.name, method: true, factory: svc.factory,
								field: svc.field, resultIndex: svc.resultIndex, line: fset.Position(x.Pos()).Line})
						}
					}
				}
				if fn, ok := x.Fun.(*ast.SelectorExpr); ok && fn.Sel.Name == "Join" {
					var parts []string
					for _, arg := range x.Args {
						literal, ok := arg.(*ast.BasicLit)
						if !ok || literal.Kind != token.STRING {
							parts = nil
							break
						}
						value, _ := strconv.Unquote(literal.Value)
						parts = append(parts, value)
					}
					if len(parts) > 0 {
						d.assets = append(d.assets, path.Clean(path.Join(path.Dir(file), path.Join(parts...))))
					}
				}
			}
			return true
		}
		ast.Inspect(node, visit)
		// Import changes can rebind an unchanged selector; include that binding in the fingerprint.
		bindings, _ := json.Marshal(usedImports)
		d.hash = fmt.Sprintf("%x", sha256.Sum256([]byte(nodeText(fset, node)+directives+string(bindings))))
		s.decls[d.id] = d
		return d
	}
	for _, decl := range f.Decls {
		switch x := decl.(type) {
		case *ast.FuncDecl:
			receiver := ""
			if x.Recv != nil {
				receiver = receiverName(x.Recv.List[0].Type)
			}
			staticRegistration := false
			if path.Base(file) == "register.go" && x.Name.Name == "ServicePackage" && receiver == "" {
				// Fingerprint first: normalizeRegistration rewrites this AST in place
				// (body.Elts = remaining), so a later call would see the lists already gone.
				if shape := registrationShape(x, imports); shape != "" {
					if s.registrationShapes == nil {
						s.registrationShapes = map[string]string{}
					}
					s.registrationShapes[file] = shape
				}
				if mappings, field, static := normalizeRegistration(x, imports); mappings != nil {
					if s.registrations == nil {
						s.registrations = map[string]map[string]string{}
					}
					s.registrations[file] = mappings
					staticRegistration = static
				} else {
					if s.registrationIssues == nil {
						s.registrationIssues = map[string]string{}
					}
					s.registrationIssues[file] = field
				}
			}
			add(x.Name.Name, receiver, x).staticRegistration = staticRegistration
		case *ast.GenDecl:
			inherited := false
			if x.Tok == token.CONST {
				ast.Inspect(x, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok && id.Name == "iota" {
						inherited = true
					}
					if value, ok := n.(*ast.ValueSpec); ok && len(value.Values) == 0 {
						inherited = true
					}
					return true
				})
			}
			for _, spec := range x.Specs {
				switch value := spec.(type) {
				case *ast.ValueSpec:
					for _, name := range value.Names {
						var d *declaration
						if inherited {
							d = add(name.Name, "", x)
						} else {
							d = add(name.Name, "", value)
						}
						if x.Tok == token.CONST {
							d.isConst = true
						}
					}
				case *ast.TypeSpec:
					add(value.Name.Name, "", value)
				}
			}
		}
	}
	return nil
}

func readSnapshot(ref string) (*snapshot, error) {
	s := &snapshot{decls: map[string]*declaration{}, files: map[string]bool{}, assets: map[string]string{}}
	cmd := exec.Command("git", "archive", ref, "alicloud/")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	reader := tar.NewReader(pipe)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return nil, err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		data, err := io.ReadAll(reader)
		if err == nil {
			s.files[header.Name] = true
			if strings.HasSuffix(header.Name, ".go") {
				err = parseSource(s, header.Name, data)
			} else {
				s.assets[header.Name] = fmt.Sprintf("%x", sha256.Sum256(data))
			}
		}
		if err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return nil, err
		}
	}
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("git archive %s: %w: %s", ref, err, strings.TrimSpace(stderr.String()))
	}
	return s, nil
}

// moduleSummary captures the semantic content of a go.mod file that the shared
// dependency gate compares. Comment text, `// indirect` markers and directive
// positions carry no module-graph semantics and are ignored; every field below
// changing the build graph must keep the manual blocker in place.
type moduleSummary struct {
	module, goVersion, toolchain string
	require                      map[string]string
	replace                      map[string]string
	exclude                      map[string]bool
	retract                      map[string]bool
	unknown                      map[string]bool
	invalid                      string
}

// isModPunct reports whether a token is go.mod grammar punctuation. Such a
// token can never be a module path, version or quoted string, so a directive
// argument made of punctuation is malformed instead of a real value.
func isModPunct(token string) bool {
	switch token {
	case "(", ")", "[", "]", ",", "=>":
		return true
	}
	return false
}

// tokenizeModLine splits one go.mod line into grammar tokens: whitespace
// separated words, `=>` and the `()[]{},` punctuation as standalone tokens, and
// double-quoted strings kept byte-for-byte including the quotes so two paths
// that differ only inside the quotes stay two distinct values. A `//` sequence
// outside a quoted string starts a comment only at a token boundary (line
// start or after whitespace or punctuation), matching go.mod lexing; a `//`
// glued inside a word is malformed there, so it reports ok=false here instead
// of silently truncating the token. Constructs outside the deliberately
// supported subset — backslash escapes, backquoted raw strings, a quote glued
// to a word or quoted string, a bare `=`, an unterminated string — report
// ok=false so the gate fails closed instead of guessing at the line's meaning.
func tokenizeModLine(text string) (tokens []string, ok bool) {
	for i := 0; i < len(text); {
		c := text[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '"':
			// Quoted string token: keep the quotes and every byte in between.
			end := strings.IndexByte(text[i+1:], '"')
			if end < 0 || strings.IndexByte(text[i+1:i+1+end], '\\') >= 0 {
				return nil, false
			}
			tokens = append(tokens, text[i:i+end+2])
			i += end + 2
			if i < len(text) {
				switch d := text[i]; {
				case d == ' ' || d == '\t' || d == '\r' || d == '(' || d == ')' || d == '[' || d == ']' || d == ',':
				default:
					return nil, false // anything but whitespace or list punctuation glued to a quoted string is unsupported
				}
			}
		case c == '/' && i+1 < len(text) && text[i+1] == '/':
			return tokens, true // comment: the rest of the line has no semantics
		case c == '=':
			if i+1 >= len(text) || text[i+1] != '>' {
				return nil, false
			}
			tokens = append(tokens, "=>")
			i += 2
		case c == '`' || c == '\\':
			return nil, false // raw strings and escapes are unsupported
		case c == '(' || c == ')' || c == '[' || c == ']' || c == ',':
			tokens = append(tokens, string(c))
			i++
		default:
			// Bare word: runs until whitespace, punctuation, a quote, a
			// backslash or `=`. Comments only start at a token boundary (the
			// case above), so a `//` found inside a word is malformed go.mod,
			// not a comment: report it instead of silently truncating the
			// token, which would let two versions differing only in that
			// glued suffix compare as equal.
			start := i
			for i < len(text) {
				d := text[i]
				if d == ' ' || d == '\t' || d == '\r' || d == '"' || d == '`' || d == '\\' || d == '=' || d == '(' || d == ')' || d == '[' || d == ']' || d == ',' {
					break
				}
				i++
			}
			if i < len(text) && text[i] == '"' {
				return nil, false // a quote glued to a word is unsupported
			}
			if strings.Contains(text[start:i], "//") {
				return nil, false // a // glued inside a word is malformed, not a comment
			}
			tokens = append(tokens, text[start:i])
		}
	}
	return tokens, true
}

// parseGoMod parses the semantic directives of a go.mod file line by line.
// Anything unexpected leaves `invalid` set: the gate then keeps the manual
// blocker instead of guessing at the file's meaning.
func parseGoMod(data []byte) *moduleSummary {
	summary := &moduleSummary{require: map[string]string{}, replace: map[string]string{}, exclude: map[string]bool{}, retract: map[string]bool{}, unknown: map[string]bool{}}
	fail := func(reason string, line int) *moduleSummary {
		summary.invalid = fmt.Sprintf("%s on line %d", reason, line)
		return summary
	}
	record := func(directive string, fields []string, line int) {
		switch directive {
		case "require":
			if len(fields) != 2 || isModPunct(fields[0]) || isModPunct(fields[1]) {
				fail("require entry needs a path and a version", line)
				return
			}
			path, version := fields[0], fields[1]
			if _, duplicate := summary.require[path]; duplicate {
				fail("duplicate require entry for "+path, line)
				return
			}
			summary.require[path] = version
		case "replace":
			arrow := -1
			for i, field := range fields {
				if field == "=>" {
					arrow = i
					break
				}
			}
			if arrow < 1 || arrow > len(fields)-2 {
				fail("replace entry needs old => new module specs", line)
				return
			}
			old, target := fields[:arrow:arrow], fields[arrow+1:]
			if len(old) > 2 || len(target) > 2 {
				fail("replace entry needs old => new module specs", line)
				return
			}
			for _, side := range [][]string{old, target} {
				for _, field := range side {
					if isModPunct(field) {
						fail("replace entry needs old => new module specs", line)
						return
					}
				}
			}
			key := strings.Join(old, " ")
			if _, duplicate := summary.replace[key]; duplicate {
				fail("duplicate replace entry for "+key, line)
				return
			}
			summary.replace[key] = strings.Join(target, " ")
		case "exclude":
			if len(fields) != 2 || isModPunct(fields[0]) || isModPunct(fields[1]) {
				fail("exclude entry needs a path and a version", line)
				return
			}
			key := strings.Join(fields, " ")
			if _, duplicate := summary.exclude[key]; duplicate {
				fail("duplicate exclude entry", line)
				return
			}
			summary.exclude[key] = true
		case "retract":
			for _, field := range fields {
				if field == "(" || field == ")" || field == "=>" {
					fail("retract entry has stray punctuation", line)
					return
				}
			}
			key := strings.Join(fields, " ")
			if _, duplicate := summary.retract[key]; duplicate {
				fail("duplicate retract entry", line)
				return
			}
			summary.retract[key] = true
		default:
			summary.unknown[directive+" "+strings.Join(fields, " ")] = true
		}
	}
	setScalar := func(field *string, directive, value string, line int) {
		if *field != "" {
			fail("duplicate "+directive+" directive", line)
			return
		}
		*field = value
	}
	block := ""
	for line, raw := range strings.Split(string(data), "\n") {
		fields, ok := tokenizeModLine(raw)
		if !ok {
			return fail("unsupported quoting or token construct", line+1)
		}
		if len(fields) == 0 {
			continue
		}
		if block != "" {
			if fields[0] == ")" {
				if len(fields) != 1 {
					return fail("unexpected tokens after block close", line+1)
				}
				block = ""
				continue
			}
			if block == "?" {
				summary.unknown[strings.Join(fields, " ")] = true
				continue
			}
			record(block, fields, line+1)
			if summary.invalid != "" {
				return summary
			}
			continue
		}
		switch fields[0] {
		case "module", "go", "toolchain":
			if len(fields) != 2 || isModPunct(fields[1]) {
				return fail(fields[0]+" directive needs exactly one value", line+1)
			}
			switch fields[0] {
			case "module":
				setScalar(&summary.module, "module", fields[1], line+1)
			case "go":
				setScalar(&summary.goVersion, "go", fields[1], line+1)
			case "toolchain":
				setScalar(&summary.toolchain, "toolchain", fields[1], line+1)
			}
		case "require", "replace", "exclude", "retract":
			if len(fields) == 2 && fields[1] == "(" {
				block = fields[0]
				continue
			}
			record(fields[0], fields[1:], line+1)
		default:
			if len(fields) == 2 && fields[1] == "(" {
				block = "?"
				summary.unknown[fields[0]+" ("] = true
				continue
			}
			summary.unknown[strings.Join(fields, " ")] = true
		}
		if summary.invalid != "" {
			return summary
		}
	}
	if block != "" {
		summary.invalid = "unterminated " + block + " block"
	}
	return summary
}

// goModSemanticallyUnchanged reports whether two parsed go.mod files define
// the identical module graph. Parse anomalies or any unknown directive on
// either side return false so the manual blocker stays in place: the parser
// does not understand those semantics, so equality of the raw text is not
// proof that the module graph is unchanged.
func goModSemanticallyUnchanged(before, after *moduleSummary) bool {
	if before.invalid != "" || after.invalid != "" {
		return false
	}
	if len(before.unknown) > 0 || len(after.unknown) > 0 {
		return false
	}
	if before.module != after.module || before.goVersion != after.goVersion || before.toolchain != after.toolchain {
		return false
	}
	if len(before.require) != len(after.require) {
		return false
	}
	for modulePath, version := range before.require {
		if other, ok := after.require[modulePath]; !ok || other != version {
			return false
		}
	}
	if len(before.replace) != len(after.replace) {
		return false
	}
	for old, spec := range before.replace {
		if other, ok := after.replace[old]; !ok || other != spec {
			return false
		}
	}
	sameSet := func(before, after map[string]bool) bool {
		if len(before) != len(after) {
			return false
		}
		for key := range before {
			if !after[key] {
				return false
			}
		}
		return true
	}
	if !sameSet(before.exclude, after.exclude) || !sameSet(before.retract, after.retract) {
		return false
	}
	return true
}

// dependencyBlockers reports manual-review blockers for go.mod and go.sum
// changes between two revisions. A changed module file only reaches the call
// graph when its full semantic content — module/go/toolchain values, every
// require path and version, and the replace/exclude/retract sets — is
// provably unchanged; comment edits and indirect/direct marker or position
// moves are the only tolerated differences. Quoted tokens compare
// byte-for-byte, so two local paths differing only inside quotes stay a real
// change. Any doubt (read failure, parse anomaly including unsupported
// quoting or duplicate entries, any unknown directive, byte-level go.sum
// difference) keeps the manual blocker, so the gate fails closed.
func dependencyBlockers(base, head string, files []string) []string {
	var blockers []string
	changed := map[string]bool{}
	for _, file := range files {
		changed[file] = true
	}
	if changed["go.mod"] {
		before, beforeErr := command("show", base+":go.mod")
		after, afterErr := command("show", head+":go.mod")
		if beforeErr != nil || afterErr != nil || !goModSemanticallyUnchanged(parseGoMod(before), parseGoMod(after)) {
			blockers = append(blockers, "manual ACC scope decision required for shared dependency change: go.mod")
		}
	}
	if changed["go.sum"] {
		before, beforeErr := command("show", base+":go.sum")
		after, afterErr := command("show", head+":go.sum")
		if beforeErr != nil || afterErr != nil || !bytes.Equal(before, after) {
			blockers = append(blockers, "manual ACC scope decision required for shared dependency change: go.sum")
		}
	}
	return blockers
}

func resourceFile(file string, registered map[string]bool) bool {
	if registered[file] {
		return true
	}
	if strings.HasSuffix(file, "_test.go") {
		return false
	}
	// In a registered service package only actual factory files are entrypoints.
	// A helper's spelling must never manufacture another Terraform entity.
	if registered[path.Dir(file)+"/"] {
		return false
	}
	for _, prefix := range []string{"resource_", "data_source_alicloud_", "ephemeral_", "action_", "list_"} {
		if strings.HasPrefix(path.Base(file), prefix) {
			return true
		}
	}
	return false
}

func service(d *declaration) bool {
	name := path.Base(d.file)
	return strings.HasPrefix(name, "service_") || name == "service.go" || strings.HasSuffix(name, "_service.go") ||
		(strings.HasPrefix(d.file, "alicloud/service/") && strings.HasSuffix(d.receiver, "Service"))
}

type edge struct {
	caller, ambiguity string
	viaTestType       bool
}

// unexportedExposure reports which unexported package-level type declarations
// are reachable from the exported surface of their package: an exported
// declaration referencing the unexported type in its signature or body, an
// exported struct exposing it as a field type, an already reachable
// declaration (an exposed type's methods, an exposed factory's results)
// carrying it further, or a package initializer (a non-test init function or
// a package-level variable with an initialization expression, both of which
// run on import regardless of the exported surface and may register
// unexported values with importing packages) referencing it gives values of
// that type a path to originate outside the package. Reachability iterates
// to a fixed point, so the result never shrinks below the directly
// referenced set. It remains a conservative over-approximation: types
// without a recorded channel are still assumed unreachable from other
// packages, which keeps fallback candidate pruning fail-closed for
// genuinely ambiguous cases.
func unexportedExposure(s *snapshot) map[string]bool {
	exposed := map[string]bool{}
	reachable := func(d *declaration) bool {
		if ast.IsExported(d.name) && (d.receiver == "" || ast.IsExported(d.receiver)) {
			return true
		}
		// Package initializers run on import even when nothing exported
		// references them: init functions and package-level variable
		// initializers may hand unexported values to importing packages
		// through registry side effects or interface satisfaction.
		if d.receiver == "" && ((d.isFunc && d.name == "init") || d.varInit) {
			return true
		}
		return exposed[d.pkg+":"+d.name] || d.receiver != "" && exposed[d.pkg+":"+d.receiver]
	}
	for changed := true; changed; {
		changed = false
		for _, d := range s.decls {
			if d.test || !reachable(d) {
				continue
			}
			for _, ref := range d.refs {
				if !ref.method && ref.receiver == "" && ref.pkg == d.pkg && !ast.IsExported(ref.name) && !exposed[ref.pkg+":"+ref.name] {
					exposed[ref.pkg+":"+ref.name] = true
					changed = true
				}
			}
			for _, field := range d.structFields {
				if field.pkg == d.pkg && !ast.IsExported(field.name) && !exposed[field.pkg+":"+field.name] {
					exposed[field.pkg+":"+field.name] = true
					changed = true
				}
			}
			for _, result := range d.results {
				if result.pkg == d.pkg && !ast.IsExported(result.name) && !exposed[result.pkg+":"+result.name] {
					exposed[result.pkg+":"+result.name] = true
					changed = true
				}
			}
		}
	}
	return exposed
}

func reverseGraph(s *snapshot) map[string][]edge {
	index := map[string][]string{}
	methods := map[string]map[string]bool{}
	for id, d := range s.decls {
		// Go package initializers cannot be referenced by name. Keep their
		// outgoing dependencies without creating edges between distinct inits.
		if d.name == "init" && d.receiver == "" {
			continue
		}
		key := d.pkg + ":" + d.name
		if d.receiver != "" {
			receiver := d.pkg + ":" + d.receiver
			if methods[receiver] == nil {
				methods[receiver] = map[string]bool{}
			}
			methods[receiver][d.name+d.signature] = true
			key = d.pkg + ":*." + d.name
			if !d.test {
				index["method:"+d.name] = append(index["method:"+d.name], id)
			} else {
				key := "test-method:" + path.Dir(d.file) + ":" + d.name
				index[key] = append(index[key], id)
				index["test-method:*:"+d.name] = append(index["test-method:*:"+d.name], id)
			}
			index[d.pkg+":"+d.receiver+"."+d.name] = append(index[d.pkg+":"+d.receiver+"."+d.name], id)
			if !d.test {
				qualified := strings.Split(d.pkg, "#")[0] + ":" + d.receiver + "." + d.name
				index[qualified] = append(index[qualified], id)
			}
		}
		index[key] = append(index[key], id)
		if d.test && d.receiver == "" && ast.IsExported(d.name) && !strings.HasSuffix(d.pkg, "_test") {
			// go test makes exported internal-test declarations visible to
			// the external test package in this directory only.
			index["test-export:"+d.pkg+":"+d.name] = append(index["test-export:"+d.pkg+":"+d.name], id)
		}
		if d.receiver == "" && !d.test {
			index[strings.Split(d.pkg, "#")[0]+":"+d.name] = append(index[strings.Split(d.pkg, "#")[0]+":"+d.name], id)
		}
	}
	var interfaceMethods func(string, map[string]bool) ([]string, bool)
	interfaceMethods = func(key string, active map[string]bool) ([]string, bool) {
		ids := index[key]
		if len(ids) != 1 || active[key] || s.decls[ids[0]].interfaceMethods == nil {
			return nil, false
		}
		active[key] = true
		defer delete(active, key)
		d := s.decls[ids[0]]
		var signatures []string
		for _, method := range d.interfaceMethods {
			if strings.HasPrefix(method, "@") {
				embedded, ok := interfaceMethods(d.pkg+":"+method[1:], active)
				if !ok {
					return nil, false
				}
				signatures = append(signatures, embedded...)
			} else {
				signatures = append(signatures, method)
			}
		}
		return signatures, len(signatures) != 0
	}
	interfaces := map[string][]string{}
	for _, d := range s.decls {
		if d.interfaceMethods == nil {
			continue
		}
		key := d.pkg + ":" + d.name
		signatures, ok := interfaceMethods(key, map[string]bool{})
		if !ok {
			continue
		}
		for receiver, implemented := range methods {
			if !strings.HasPrefix(receiver, strings.Split(d.pkg, "#")[0]+"#") {
				continue
			}
			matches := true
			for _, signature := range signatures {
				if !implemented[signature] {
					matches = false
					break
				}
			}
			if matches {
				interfaces[key] = append(interfaces[key], receiver)
			}
		}
	}
	// Unexported declarations are only reachable from their own package under Go
	// visibility, unless an exported declaration exposes the unexported type:
	// values of that type can then originate outside its package, so cross-package
	// fallback candidates on its methods must stay fail-closed in that case.
	exposed := unexportedExposure(s)
	// visibleFrom reports whether a fallback candidate can be referenced by a
	// call site in callerPkg: same-package calls always can, exported receivers
	// and functions always can, and an unexported receiver only when its type
	// is reachable from the exported surface of its package.
	visibleFrom := func(m *declaration, callerPkg string) bool {
		targetPkg := strings.Split(m.pkg, "#")[0]
		if targetPkg == callerPkg {
			return true
		}
		if m.receiver == "" {
			return ast.IsExported(m.name)
		}
		if ast.IsExported(m.receiver) {
			return true
		}
		// The exposure map is keyed by the full package id (directory#pkgname,
		// possibly a build-variant suffix); m.pkg carries that same form.
		return exposed[m.pkg+":"+m.receiver]
	}
	graph := map[string][]edge{}
	for id, d := range s.decls {
		// Frameworks can invoke test methods through interfaces at construction sites.
		if d.test && d.receiver != "" {
			for _, typ := range index[d.pkg+":"+d.receiver] {
				if s.decls[typ].test && s.decls[typ].namedType {
					graph[id] = append(graph[id], edge{caller: typ, viaTestType: true})
				}
			}
		}
		for _, ref := range d.refs {
			if ref.factory {
				// A factory in another module (fc.NewClient, cloudapi.Create...)
				// returns that module's types. Go forbids declaring methods or
				// fields on foreign types, so no repo declaration can be the
				// target of the reference: resolve nothing and record no edge
				// instead of fanning the result out to same-named methods here.
				if ref.pkg != "" && !inModule(ref.pkg) {
					continue
				}
				targetPkg, targetName := ref.pkg, ref.receiver
				result := reference{}
				for depth := 0; depth < 5; depth++ {
					factories := index[targetPkg+":"+targetName]
					if len(factories) != 1 {
						break
					}
					factory := s.decls[factories[0]]
					if factory.factoryAlias.name != "" {
						targetPkg, targetName = factory.factoryAlias.pkg, factory.factoryAlias.name
						continue
					}
					if ref.resultIndex < len(factory.results) {
						result = factory.results[ref.resultIndex]
					}
					break
				}
				// A method call on a factory-produced receiver (svc := NewSvc(...))
				// resolves in two steps: the receiver factory's result type,
				// then the method indexed under <pkg>:<Struct>.<Method>.
				if result.name == "" {
					if owner, method, found := strings.Cut(ref.receiver, "."); found {
						ownerPkg, ownerType := ref.pkg, reference{}
						for depth := 0; depth < 5; depth++ {
							factories := index[ownerPkg+":"+owner]
							if len(factories) != 1 {
								break
							}
							factory := s.decls[factories[0]]
							if factory.factoryAlias.name != "" {
								ownerPkg, owner = factory.factoryAlias.pkg, factory.factoryAlias.name
								continue
							}
							if len(factory.results) > 0 {
								ownerType = factory.results[0]
							}
							break
						}
						if ownerType.name != "" {
							if methodDecls := index[ownerType.pkg+":"+ownerType.name+"."+method]; len(methodDecls) == 1 {
								if m := s.decls[methodDecls[0]]; ref.resultIndex < len(m.results) {
									result = m.results[ref.resultIndex]
								}
							}
						}
					}
				}
				if result.pkg != "" && !inModule(result.pkg) && result.pointer {
					// The factory's declared result type is a foreign pointer
					// — an SDK response struct. Go forbids declaring methods
					// or fields on foreign types, so no repo declaration can
					// be selected through it and this reference records no
					// edge (the original externalPointer rule).
					continue
				}
				// A foreign NON-pointer result is conventionally an
				// interface (fw.Provider, res.Resource, validator.String)
				// that repository code may implement. Keep the foreign
				// identity flowing into the method resolution: when no
				// concrete implementation matches, the dynamic fail-closed
				// fan-out below expands the candidate suite instead of
				// silently losing the consumers.
				ref.pkg, ref.receiver = result.pkg, result.name
				if ref.receiver == "" {
					ref.pkg = d.pkg
				}
			}
			if ref.field != "" {
				if ref.pkg != "" && !inModule(ref.pkg) {
					// A selector chain rooted at a type declared outside this
					// module resolves its members in that module: a package
					// here cannot declare methods or fields on a foreign type,
					// so no declaration in this repo can be the target of this
					// reference. Resolving it to the caller's package would
					// instead wipe the receiver and fan the reference out to
					// every same-named method in the repo.
					continue
				}
				types := index[ref.pkg+":"+ref.receiver]
				resolved := reference{pkg: d.pkg}
				if len(types) == 1 {
					if field, ok := s.decls[types[0]].structFields[ref.field]; ok {
						if field.name == "" || len(index[field.pkg+":"+field.name]) == 0 {
							// The field's own type is anonymous, predeclared or
							// declared outside this module: no declaration in
							// this repository can be selected through it, so no
							// edge is recorded instead of wiping the receiver
							// and fanning the reference out to every same-named
							// method in the repo.
							continue
						}
						resolved = field
					}
				}
				ref.pkg, ref.receiver = resolved.pkg, resolved.name
			}
			key := ref.pkg + ":" + ref.name
			if ref.method {
				key = ref.pkg + ":*." + ref.name
			}
			matches := index[key]
			if !ref.method && d.test && strings.HasSuffix(d.pkg, "_test") && ref.pkg == path.Dir(d.file) {
				matches = append(append([]string{}, matches...), index["test-export:"+strings.TrimSuffix(d.pkg, "_test")+":"+ref.name]...)
			}
			unresolved, interfaceCall := false, false
			if ref.method {
				testDir := "*"
				if d.test {
					testDir = path.Dir(d.file)
				}
				testMethods := index["test-method:"+testDir+":"+ref.name]
				if ref.receiver != "" {
					matches = index[ref.pkg+":"+ref.receiver+"."+ref.name]
					if frameworkRequestMethod(ref) {
						// Provider, resource and data source take distinct named request types.
						interfaceCall = true
						for _, candidates := range [][]string{index["method:"+ref.name], testMethods} {
							for _, target := range candidates {
								if kind := s.decls[target].requestPackage; kind == "" || kind == ref.pkg {
									matches = append(matches, target)
								}
							}
						}
					}
					if implementations := interfaces[ref.pkg+":"+ref.receiver]; len(implementations) > 0 {
						interfaceCall = true
						for _, receiver := range implementations {
							matches = append(matches, index[receiver+"."+ref.name]...)
						}
					}
					concreteStruct := false
					if len(matches) == 0 {
						types := index[ref.pkg+":"+ref.receiver]
						if len(types) == 1 {
							typ := s.decls[types[0]]
							concreteStruct = typ.structFields != nil && !typ.mayPromoteOptionalCallbacks
						}
					}
					if ref.optionalCallback && len(matches) == 0 {
						if concreteStruct {
							continue
						}
					} else if !ref.factory && len(matches) == 0 && (strings.HasPrefix(ref.pkg, "alicloud/") || strings.HasPrefix(ref.pkg, "alicloud#")) {
						if !concreteStruct {
							// Same-named methods on unexported receivers of other packages
							// cannot be the target of this call site under Go visibility.
							callerPkg := strings.Split(d.pkg, "#")[0]
							visible := make([]string, 0, len(index["method:"+ref.name]))
							for _, target := range index["method:"+ref.name] {
								if visibleFrom(s.decls[target], callerPkg) {
									visible = append(visible, target)
								}
							}
							matches = visible
							unresolved = true
						}
					}
					if ref.factory && len(matches) == 0 && concreteStruct {
						continue
					}
				} else if !ref.optionalCallback && !ref.factory {
					callerPkg := strings.Split(d.pkg, "#")[0]
					candidates := map[string]bool{}
					for _, target := range append(append([]string{}, index["method:"+ref.name]...), index[key]...) {
						if visibleFrom(s.decls[target], callerPkg) {
							candidates[target] = true
						}
					}
					matches = sortedKeys(candidates)
					unresolved = true
				}
				// An unindexed factory result may be an interface implemented by this repo.
				dynamic := ref.optionalCallback || ref.factory
				if dynamic && !interfaceCall && (ref.receiver == "" || len(matches) == 0) {
					// A production caller may receive test implementations from importing test binaries.
					callerPkg := strings.Split(d.pkg, "#")[0]
					dynamicMatches := append([]string{}, index["method:"+ref.name]...)
					dynamicMatches = append(dynamicMatches, testMethods...)
					visible := make([]string, 0, len(dynamicMatches))
					for _, target := range dynamicMatches {
						// Test implementations are exempt from visibility pruning:
						// interface dispatch is not limited by type-name visibility,
						// and unexported test mocks never enter the exposure map.
						if s.decls[target].test || visibleFrom(s.decls[target], callerPkg) {
							visible = append(visible, target)
						}
					}
					matches = visible
					unresolved = true
				}
			}
			ambiguity := ""
			if ref.method && !interfaceCall && (len(matches) > 1 || unresolved) {
				candidates := map[string]bool{}
				for _, target := range matches {
					method := s.decls[target]
					candidates[fmt.Sprintf("%s.%s (%s)", method.receiver, method.name, method.file)] = true
				}
				reason := "receiver type could not be resolved"
				if ref.receiver != "" && !unresolved {
					reason = "multiple declarations match the receiver (check build variants)"
				}
				ambiguity = fmt.Sprintf("%s:%d: cannot determine AccTest impact of %s: %s; candidates: %s",
					d.file, ref.line, ref.name, reason, strings.Join(sortedKeys(candidates), ", "))
			} else if len(matches) > 1 && !interfaceCall {
				ambiguity = "multiple declarations match " + key + " in " + d.file + " (check build variants)"
			}
			for _, target := range matches {
				if target != id {
					graph[target] = append(graph[target], edge{caller: id, ambiguity: ambiguity})
				}
			}
		}
		for _, file := range d.assets {
			if _, found := s.assets[file]; found {
				graph["asset:"+file] = append(graph["asset:"+file], edge{caller: id})
			}
		}
	}
	return graph
}

func sortedKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// stateWritingDeclarations marks every declaration that writes package-level
// storage directly or through a call to a same-package function, function
// value or method. A certified unit consumer can hand a callback to such a
// helper and the stored value then reaches acceptance tests through storage
// the reference graph never connects, so the closure stays conservative: a
// callee name matching several declarations (build variants, shadowing,
// method-name wildcards for unresolved receivers) follows every match, and
// call cycles mark each participant.
func stateWritingDeclarations(s *snapshot) map[string]bool {
	byName := map[string][]*declaration{}
	for _, d := range s.decls {
		if d.receiver == "" {
			byName[d.pkg+"::"+d.name] = append(byName[d.pkg+"::"+d.name], d)
			continue
		}
		// Receiver methods are delegation targets like plain functions: index
		// them by declared receiver and by bare method name so a call whose
		// receiver type stayed unresolved still reaches them.
		byName[d.pkg+"::"+d.receiver+"."+d.name] = append(byName[d.pkg+"::"+d.receiver+"."+d.name], d)
		byName[d.pkg+"::*."+d.name] = append(byName[d.pkg+"::*."+d.name], d)
	}
	// callee id -> caller ids; only names resolving inside the same package.
	callers := map[string][]string{}
	for id, d := range s.decls {
		for _, name := range d.callees {
			for _, target := range byName[d.pkg+"::"+name] {
				callers[target.id] = append(callers[target.id], id)
			}
		}
	}
	writes := map[string]bool{}
	for id, d := range s.decls {
		if len(d.packageStateWrites) != 0 {
			writes[id] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for callee, ids := range callers {
			if !writes[callee] {
				continue
			}
			for _, id := range ids {
				if !writes[id] {
					writes[id] = true
					changed = true
				}
			}
		}
	}
	return writes
}

// A _test.go file is compiled only into its directory's test binary. A production
// file can reach other binaries through imports, including imports removed in head.
func possibleConsumers(before, after *snapshot, file string) (tests, production map[string]bool) {
	dir := path.Dir(file)
	tests, production = map[string]bool{dir: true}, map[string]bool{}
	if strings.HasSuffix(file, "_test.go") {
		return
	}
	queue := []string{dir}
	// Only alicloud/ was indexed. An in-module import outside that tree can
	// transitively import the changed package, so include its importers too.
	for _, snap := range []*snapshot{before, after} {
		for dependency := range snap.importers {
			if dependency != "alicloud" && !strings.HasPrefix(dependency, "alicloud/") {
				queue = append(queue, dependency)
			}
		}
	}
	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]
		if production[pkg] {
			continue
		}
		production[pkg] = true
		for _, snap := range []*snapshot{before, after} {
			for importer := range snap.importers[pkg] {
				dir := path.Dir(importer)
				tests[dir] = true
				if !strings.HasSuffix(importer, "_test.go") {
					queue = append(queue, dir)
				}
			}
		}
	}
	return
}

func selectScope(before, after *snapshot, files []string) accScope {
	result := accScope{Packages: map[string][]string{}, ResourceFiles: []string{}, Reasons: map[string][]string{}, Blocked: []string{}}
	selected, resources, blocked := map[string]bool{}, map[string]bool{}, map[string]bool{}
	accOnly := map[string]bool{}
	blockAcc := func(reason string) {
		accOnly[reason] = true
		blocked[reason] = true
	}
	missingCoverage := map[string]map[string]bool{}
	directResources := map[string]bool{}
	// File moves do not remove a uniquely identified symbol. Preserve package,
	// receiver and declaration name; ambiguous moves still require review.
	relocated := map[string]*declaration{}
	afterSymbols := map[string][]*declaration{}
	for _, d := range after.decls {
		key := d.pkg + ":" + d.receiver + ":" + d.name
		afterSymbols[key] = append(afterSymbols[key], d)
	}
	for id, d := range before.decls {
		if !after.files[d.file] {
			matches := afterSymbols[d.pkg+":"+d.receiver+":"+d.name]
			if len(matches) == 1 && matches[0].file != d.file && matches[0].test == d.test && (!d.acc || matches[0].acc) {
				relocated[id] = matches[0]
			}
		}
	}
	movedFiles := map[string]string{}
	beforeEntries, afterEntries := factoryFiles(before), factoryFiles(after)
	beforeFactories := map[string]bool{}
	for file, mappings := range before.registrations {
		for _, factory := range mappings {
			beforeFactories[path.Dir(file)+":"+factory] = true
		}
	}
	moveTargets, unresolvedMove := map[string]map[string]bool{}, map[string]bool{}
	for id, d := range before.decls {
		if !after.files[d.file] && beforeEntries[d.file] && d.receiver == "" && beforeFactories[path.Dir(d.file)+":"+d.name] {
			if moveTargets[d.file] == nil {
				moveTargets[d.file] = map[string]bool{}
			}
			if target := relocated[id]; target != nil && afterEntries[target.file] {
				moveTargets[d.file][target.file] = true
			} else {
				unresolvedMove[d.file] = true
			}
		}
	}
	for file, targets := range moveTargets {
		if len(targets) == 1 && !unresolvedMove[file] {
			movedFiles[file] = sortedKeys(targets)[0]
		}
	}
	changedFiles := map[string]bool{}
	for _, file := range files {
		changedFiles[file] = true
		if before.hazards[file] != after.hazards[file] || strings.Contains(after.hazards[file], "//go:build") || strings.Contains(after.hazards[file], "// +build") {
			blocked["build/directive/side-effect import scope requires manual review: "+file] = true
		}
	}
	selectTest := func(d *declaration, reason string) {
		if d.test && d.acc {
			selected[d.id] = true
			key := path.Dir(d.file) + ":" + d.name
			result.Reasons[key] = append(result.Reasons[key], reason)
		}
	}
	companion := func(file, testFile string) bool {
		stem := strings.TrimSuffix(file, ".go")
		return testFile == stem+"_test.go" || (strings.HasPrefix(testFile, stem+"_") &&
			!after.files[strings.TrimSuffix(testFile, "_test.go")+".go"])
	}
	selectResource := func(file, reason string) {
		if moved := movedFiles[file]; moved != "" {
			file = moved
		}
		resources[file] = true
		found := false
		for _, d := range after.decls {
			if !d.test || !d.acc {
				continue
			}
			if companion(file, d.file) {
				selectTest(d, reason)
				found = true
			}
		}
		if !found {
			if missingCoverage[file] == nil {
				missingCoverage[file] = map[string]bool{}
			}
			missingCoverage[file][reason] = true
		}
	}
	registered := map[string]bool{}
	entryAddresses := map[string]map[string]bool{}
	for _, snap := range []*snapshot{before, after} {
		for file := range snap.files {
			if path.Base(file) == "register.go" {
				registered[path.Dir(file)+"/"] = true
			}
		}
		factories := map[string][]string{}
		for _, d := range snap.decls {
			if !d.test && d.receiver == "" && len(d.results) == 1 && d.results[0].name != "" {
				key := path.Dir(d.file) + ":" + d.name
				factories[key] = append(factories[key], d.file)
			}
		}
		for file, mappings := range snap.registrations {
			other := before.registrations[file]
			if snap == before {
				other = after.registrations[file]
			}
			for name, factory := range mappings {
				targets := factories[path.Dir(file)+":"+factory]
				if len(targets) == 1 {
					registered[targets[0]] = true
					kind, typeName, _ := strings.Cut(name, ":")
					if snap == after {
						if entryAddresses[targets[0]] == nil {
							entryAddresses[targets[0]] = map[string]bool{}
						}
						if strings.HasSuffix(kind, "DataSources") {
							typeName = "data." + typeName
						}
						entryAddresses[targets[0]][typeName] = true
					}
				}
				if !changedFiles[file] || other[name] == factory {
					continue
				}
				reason := file + ": registration " + name + " -> " + factory
				if len(targets) != 1 {
					blocked["cannot resolve AccTest scope for "+reason] = true
					continue
				}
				directResources[targets[0]] = true
				selectResource(targets[0], reason)
			}
		}
	}
	snapshots := []*snapshot{before, after}
	graphs := []map[string][]edge{reverseGraph(before), reverseGraph(after)}
	stateWrites := []map[string]bool{stateWritingDeclarations(before), stateWritingDeclarations(after)}
	uncertain := map[string]map[string]bool{}
	expand := func(file, reason string) {
		if uncertain[file] == nil {
			uncertain[file] = map[string]bool{}
		}
		uncertain[file][reason] = true
	}
	packageWide := map[string]bool{}
	selectTestInit := func(d *declaration, reason string) {
		owner := strings.TrimSuffix(d.file, "_test.go") + ".go"
		if entryAddresses[owner][d.sweeperAddress] {
			selectResource(owner, reason)
			return
		}
		if d.sweeperAddress != "" {
			matches := map[string]bool{}
			for file, addresses := range entryAddresses {
				if path.Dir(file) == path.Dir(d.file) && addresses[d.sweeperAddress] {
					matches[file] = true
				}
			}
			for _, file := range sortedKeys(matches) {
				selectResource(file, reason)
			}
			if len(matches) > 0 || path.Dir(d.file) == "alicloud/sweep" {
				return
			}
		}
		packageWide[path.Dir(d.file)] = true
		expand(d.file, "test package initialization depends on "+reason)
	}
	hasLinkname := false
	for _, snap := range []*snapshot{before, after} {
		for _, directives := range snap.hazards {
			hasLinkname = hasLinkname || strings.Contains(directives, "//go:linkname")
		}
	}
	structReceivers := [2]map[string]bool{{}, {}}
	receiverTypes := [2]map[string]string{{}, {}}
	for i, snap := range snapshots {
		for _, decl := range snap.decls {
			if !decl.test && decl.receiver == "" && decl.structFields != nil {
				structReceivers[i][decl.pkg+":"+decl.name] = true
				if receiverTypes[i][decl.pkg+":"+decl.name] == "" {
					receiverTypes[i][decl.pkg+":"+decl.name] = decl.id
				}
			}
		}
	}
	exposures := [2]map[string]bool{unexportedExposure(before), unexportedExposure(after)}
	externalInterfaceMethods := map[string]bool{
		"String": true, "GoString": true, "Format": true, "Error": true, "Unwrap": true,
		"Is": true, "As": true, "MarshalJSON": true, "UnmarshalJSON": true, "MarshalText": true,
		"UnmarshalText": true, "MarshalBinary": true, "UnmarshalBinary": true, "Close": true,
		"Read": true, "Write": true, "ReadFrom": true, "WriteTo": true, "Seek": true,
		"ServeHTTP": true, "Len": true, "Less": true, "Swap": true, "Metadata": true,
		"Schema": true, "Configure": true, "Create": true, "Update": true, "Delete": true,
		"ImportState": true, "ModifyPlan": true, "ValidateConfig": true, "UpgradeState": true,
		"MoveState": true, "ConfigValidators": true, "Resources": true, "DataSources": true,
		"EphemeralResources": true, "Actions": true, "Functions": true, "ListResources": true,
		"MetaSchema": true, "StateStores": true, "Equal": true, "Type": true,
		"Description": true, "MarkdownDescription": true,
		// terraform-plugin-framework validator interfaces (validator.String,
		// Bool, Int64, Float64, Object, List, Set, Map) and planmodifier
		// interfaces dispatch through the same outside-the-repository path.
		"ValidateString": true, "ValidateBool": true, "ValidateInt64": true, "ValidateFloat64": true,
		"ValidateObject": true, "ValidateList": true, "ValidateSet": true, "ValidateMap": true,
		"PlanModifyString": true, "PlanModifyBool": true, "PlanModifyInt64": true, "PlanModifyFloat64": true,
		"PlanModifyObject": true, "PlanModifyList": true, "PlanModifySet": true, "PlanModifyMap": true,
	}
	isDeadServiceMethodNode := func(i int, d *declaration) bool {
		if d.test || resourceFile(d.file, registered) || snapshots[i].hazards[d.file] != "" {
			return false
		}
		if d.receiver == "" && d.isConst && strings.HasPrefix(d.file, "alicloud/service/") {
			// Constants have no initializer side effects or runtime dispatch.
			// Only a declaration removed in head whose reverse graph proves no
			// live consumer or ambiguous edge qualifies; surviving constants,
			// variables and init functions stay fail-closed.
			return before.decls[d.id] != nil && after.decls[d.id] == nil && relocated[d.id] == nil
		}
		if !service(d) {
			return false
		}
		if d.receiver == "" {
			// A deleted unexported type or function declaration in a service file
			// cannot be referenced across packages unless its own package exposes
			// it. ValueSpec declarations and init functions keep fail-closed:
			// an initializer may have registration side effects, and init runs
			// on package load regardless of references.
			return d.name != "init" && (d.isFunc || d.structFields != nil) && !ast.IsExported(d.name) &&
				!exposures[i][d.pkg+":"+d.name]
		}
		if !structReceivers[i][d.pkg+":"+d.receiver] {
			return false
		}
		if !externalInterfaceMethods[d.name] {
			return true
		}
		// Interface-named methods stay fail-closed unless the receiver is an
		// unexported type that never leaves its package: an outside interface
		// dispatch cannot reach a value the package never hands out.
		return !ast.IsExported(d.receiver) && !exposures[i][d.pkg+":"+d.receiver]
	}
	isDeadTestFuncNode := func(i int, d *declaration) bool {
		return d.test && d.isFunc && d.receiver == "" && !d.acc && !d.unit &&
			d.name != "init" && d.name != "TestMain" &&
			!strings.HasPrefix(d.name, "Test") && !strings.HasPrefix(d.name, "Benchmark") &&
			!strings.HasPrefix(d.name, "Fuzz") && !strings.HasPrefix(d.name, "Example") &&
			snapshots[i].hazards[d.file] == ""
	}
	unreferencedServiceMethod := func(seed string) bool {
		if hasLinkname {
			return false
		}
		seen := map[string]bool{}
		queue := []string{seed}
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			if moved := relocated[id]; moved != nil {
				id = moved.id
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			foundAny := false
			for i, snap := range snapshots {
				d := snap.decls[id]
				if d == nil {
					continue
				}
				foundAny = true
				if id == seed {
					if !isDeadServiceMethodNode(i, d) {
						return false
					}
				} else if !isDeadServiceMethodNode(i, d) && !isDeadTestFuncNode(i, d) {
					return false
				}
				for _, e := range graphs[i][id] {
					if e.ambiguity != "" {
						return false
					}
					queue = append(queue, e.caller)
				}
			}
			if !foundAny {
				return false
			}
		}
		return true
	}
	unreferenced := map[string]bool{}
	unusedTestFunc := func(old, current *declaration) bool {
		// Methods may be called through interfaces, and package-level values can run at init.
		if hasLinkname {
			return false
		}
		for i, d := range []*declaration{old, current} {
			if d == nil {
				continue
			}
			snap := before
			if i == 1 {
				snap = after
			}
			if !d.privateTestFunc || snap.hazards[d.file] != "" || len(graphs[i][d.id]) != 0 {
				return false
			}
		}
		return true
	}
	// Protocol servers invoke methods through interfaces. A private test
	// receiver constructed exclusively by standalone unit tests cannot be
	// delivered to an acceptance test. Receivers backed by a struct or a named
	// function type qualify: values of either shape exist only where the type
	// is named, so every construction site stays in the reference graph. Type
	// references in helpers, fixtures, initializers, or tests invoked by other
	// functions keep normal analysis. A certified consumer that mutates
	// package-level state — or delegates to a same-package helper, function or
	// method that does — breaks that proof (or the receiver method itself): the
	// stored value can reach an acceptance test through storage the reference
	// graph never connects, and so does a consumer handing the callback to
	// another module package, whose own state this analysis never inspects. In
	// both cases the receiver stays fail-closed.
	unitTestMethod := func(old, current *declaration) bool {
		if hasLinkname {
			return false
		}
		for i, d := range []*declaration{old, current} {
			if d == nil {
				continue
			}
			if !d.test || !strings.HasSuffix(d.pkg, "_test") || d.receiver == "" ||
				ast.IsExported(d.receiver) || snapshots[i].hazards[d.file] != "" {
				return false
			}
			// The receiver method may write itself into package state, directly
			// or through a same-package helper call chain.
			if stateWrites[i][d.id] {
				return false
			}
			// A call into another module package hands the callback to code whose
			// own package state this analysis never inspects, so refuse the
			// unit-only proof instead of assuming the callee stays clean.
			if len(d.externalCalls) != 0 {
				return false
			}
			// Only certify a receiver declared in the same test file.
			typ := snapshots[i].decls[d.pkg+":"+d.receiver+"@"+d.file]
			if typ == nil || (typ.structFields == nil && !typ.funcType) {
				return false
			}
			found := false
			for _, e := range graphs[i][typ.id] {
				use := snapshots[i].decls[e.caller]
				if use.receiver == d.receiver && use.pkg == d.pkg {
					continue
				}
				if e.ambiguity != "" || !use.unit || len(graphs[i][use.id]) != 0 || stateWrites[i][use.id] ||
					len(use.externalCalls) != 0 {
					return false
				}
				found = true
			}
			if !found {
				return false
			}
		}
		return true
	}
	impact := func(seed, reason, sourceFile string) (bool, bool) {
		seen := map[string]bool{}
		queue := []string{seed}
		var indirect []string
		viaType := false
		covered := false
		unit := false
		for len(queue) > 0 || len(indirect) > 0 {
			// Type references can identify AccTests, but cannot certify unit-only
			// usage. Finish explicit paths first so unitTestMethod keeps that proof.
			if len(queue) == 0 {
				queue, indirect, viaType = indirect, nil, true
			}
			id := queue[0]
			queue = queue[1:]
			if moved := relocated[id]; moved != nil {
				id = moved.id
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			d := after.decls[id]
			if d == nil {
				d = before.decls[id]
			}
			if viaType && d != nil && (d.unit || !d.isFunc && !d.namedType) {
				continue // Unit callers and package storage still require explicit evidence.
			}
			if !viaType && d != nil && d.test && d.receiver != "" && unitTestMethod(before.decls[id], after.decls[id]) {
				unit = true
				continue
			}
			if d != nil && d.test && (d.name == "init" || d.name == "TestMain") && d.receiver == "" {
				selectTestInit(d, reason)
				covered = true
				continue
			}
			// A removed test helper may have had only unit callers that
			// were removed in the same change. That evidence applies to
			// the deleted helper, never to surviving production code.
			if d != nil && d.unit && (after.decls[id] != nil ||
				(after.decls[seed] == nil && before.decls[seed] != nil && before.decls[seed].privateTestFunc)) {
				unit = true
			}
			if d := after.decls[id]; d != nil {
				if d.test && d.acc {
					selectTest(d, reason)
					covered = true
				}
				if resourceFile(d.file, registered) {
					selectResource(d.file, reason)
					covered = true
					// Provider factories register all resources; the implementation boundary is the type scope.
					continue
				}
			}
			// Framework interface methods (resource lifecycle callbacks, schema
			// validators, plan modifiers) have no repository call site by
			// design: the framework dispatches them on values of the receiver
			// type. When no repo caller exists, the dispatch impact is bounded
			// by where values of that type originate, so continue the walk
			// from the receiver type's own callers instead of fanning out to
			// every possible consumer.
			if d != nil && d.receiver != "" && externalInterfaceMethods[d.name] {
				called := false
				for i, graph := range graphs {
					for _, e := range graph[id] {
						if e.ambiguity != "" {
							if caller := snapshots[i].decls[e.caller]; caller != nil && caller.test && !caller.acc {
								// A candidate method reference whose only caller
								// is test-only code is bounded by that caller's
								// own walk below; it is not evidence that
								// repository production code calls this method,
								// so the receiver type stays eligible for the
								// precise walk.
								continue
							}
						}
						called = true
						break
					}
					if called {
						break
					}
				}
				if !called {
					for i := range receiverTypes {
						if tid := receiverTypes[i][d.pkg+":"+d.receiver]; tid != "" {
							queue = append(queue, tid)
						}
					}
				}
			}
			for i, graph := range graphs {
				for _, e := range graph[id] {
					if e.viaTestType {
						if strings.HasSuffix(sourceFile, "_test.go") {
							indirect = append(indirect, e.caller)
						}
						continue
					}
					if e.ambiguity != "" {
						// A possible call from test-only code — a unit test, a
						// test helper, a mock, or any other non-AccTest
						// declaration in a _test.go file — to a private test
						// mock or to a production method through an
						// unresolved interface receiver is bounded by that
						// declaration's own callers: test-only code is
						// outside AccTest selection, so the AccTest impact of
						// the edge is the tests that invoke the declaration,
						// not the whole service surface. Keep walking to find
						// them; acceptance-test call sites carry their own
						// edges and still expand.
						caller := snapshots[i].decls[e.caller]
						if caller != nil && caller.test && !caller.acc {
							queue = append(queue, e.caller)
							continue
						}
						if sourceFile == "" {
							// Asset seeds have no Go declaration to bound consumers.
							blocked[e.ambiguity+"; manual impact review required"] = true
						} else {
							expand(sourceFile, e.ambiguity)
							covered = true
						}
						continue
					}
					queue = append(queue, e.caller)
				}
			}
		}
		return covered, unit
	}
	all := map[string]*declaration{}
	for id, d := range before.decls {
		all[id] = d
	}
	for id, d := range after.decls {
		all[id] = d
	}
	for id, d := range all {
		old, current := before.decls[id], after.decls[id]
		if !changedFiles[d.file] || old != nil && current != nil && old.hash == current.hash && old.file == current.file {
			continue
		}
		reason := d.file + ":" + d.name
		dir := path.Dir(d.file)
		if strings.HasPrefix(dir, "alicloud/") && !strings.HasPrefix(dir, "alicloud/service/") &&
			!strings.HasPrefix(dir, "alicloud/acctest") {
			continue
		}
		if d.test || strings.HasPrefix(d.file, "alicloud/acctest/") {
			if d.acc && current == nil && relocated[id] == nil {
				blockAcc("removed/renamed AccTest " + reason + "; confirm replacement coverage")
				continue
			}
			if !d.test && d.name == "init" {
				blockAcc("test-support package initialization changed: " + reason + "; manual importer impact review required")
			} else if d.name == "init" && d.receiver == "" {
				for _, init := range []*declaration{old, current} {
					if init != nil {
						selectTestInit(init, reason)
					}
				}
			} else if d.name == "TestMain" {
				packageWide[dir] = true
				for _, test := range after.decls {
					if path.Dir(test.file) == path.Dir(d.file) {
						selectTest(test, reason)
					}
				}
			} else if !unusedTestFunc(old, current) {
				acc, unit := impact(id, reason, d.file)
				if !acc && !unit && !strings.HasPrefix(d.name, "Test") && !strings.HasPrefix(d.name, "Benchmark") && !strings.HasPrefix(d.name, "Fuzz") {
					expand(d.file, "cannot resolve test helper consumers for "+reason)
				}
			}
		} else if resourceFile(d.file, registered) {
			directResources[d.file] = true
			selectResource(d.file, reason)
		} else if service(d) {
			if covered, unit := impact(id, reason, d.file); !covered && !unit {
				if unreferencedServiceMethod(id) {
					unreferenced[reason] = true
				} else {
					expand(d.file, "cannot resolve service impact for "+reason)
				}
			}
		} else if path.Base(d.file) == "register.go" {
			if old == nil && current != nil && current.staticRegistration && after.hazards[d.file] == "" {
				continue // Each new mapping was already checked and its factory's tests selected.
			}
			// Category groups documentation pages; it never selects an AccTest. When every
			// other ServicePackage field is byte-identical, the scope is unchanged. The
			// fingerprint describes ServicePackage only, so other declarations in the
			// same file must still fall through to the manual-review blocker.
			if shape := before.registrationShapes[d.file]; d.name == "ServicePackage" && d.receiver == "" &&
				shape != "" && shape == after.registrationShapes[d.file] {
				continue
			}
			if field := after.registrationIssues[d.file]; field != "" {
				reason += " (" + field + ")"
			}
			blocked["unsupported registration change: "+reason+"; manual impact review required"] = true
		} else if strings.HasPrefix(dir, "alicloud/service/") {
			// Do not turn unknown helper consumers into a successful empty scope.
			if covered, unit := impact(id, reason, d.file); !covered && !unit {
				if unreferencedServiceMethod(id) {
					unreferenced[reason] = true
				} else {
					expand(d.file, "cannot resolve production helper consumers for "+reason)
				}
			}
		}
	}
	for file := range changedFiles {
		if !strings.HasPrefix(file, "alicloud/") || strings.HasSuffix(file, ".go") {
			continue
		}
		if before.assets[file] != after.assets[file] {
			acc, unit := impact("asset:"+file, file, "")
			if !acc && !unit && !strings.HasSuffix(file, ".md") && !strings.HasSuffix(file, ".markdown") {
				blocked["cannot resolve test fixture consumers for "+file+"; manual impact review required"] = true
			}
		}
	}
	byPackage := map[string]map[string]bool{}
	// Expand only selection uncertainty. Missing/deleted coverage, layout and
	// build constraints remain independent blockers, even with a nonempty suite.
	if len(uncertain) > 0 {
		result.FullPackages = map[string][]string{}
		fullReasons := map[string]map[string]bool{}
		cases := map[string][]*declaration{}
		for _, d := range after.decls {
			if d.test && d.acc {
				dir := path.Dir(d.file)
				cases[dir] = append(cases[dir], d)
			}
		}
		// Capture proven resource scope before considering any fallback.
		// An earlier speculative expansion must never validate a later one.
		owners := map[string]int{}
		unproven := map[string][]string{}
		for file := range after.files {
			if !resourceFile(file, registered) {
				continue
			}
			dir := path.Dir(file)
			for _, test := range cases[dir] {
				if companion(file, test.file) {
					owners[dir]++
					if !resources[file] {
						unproven[dir] = append(unproven[dir], file)
					}
					break
				}
			}
		}
		for file, reasons := range uncertain {
			block := func(message string) {
				if strings.HasSuffix(file, "_test.go") {
					blockAcc(message)
				} else {
					blocked[message] = true
				}
			}
			tests, production := possibleConsumers(before, after, file)
			services := map[string]bool{}
			for dir := range tests {
				if strings.HasPrefix(dir, "alicloud/service/") && len(cases[dir]) != 0 {
					services[dir] = true
				}
			}
			if len(services) > 1 {
				block(fmt.Sprintf("%s: unresolved impact would expand to %d service packages; resolve the caller or review the affected resources before dispatch: %s",
					file, len(services), strings.Join(sortedKeys(reasons), "; ")))
				continue
			}
			mixed := false
			for dir := range tests {
				if !packageWide[dir] && owners[dir] > 1 && len(unproven[dir]) != 0 {
					sort.Strings(unproven[dir])
					block(fmt.Sprintf("%s: unresolved impact would include unproven resource suites in %s; verify the consumers before dispatch (%d unproven, e.g. %s): %s",
						file, dir, len(unproven[dir]), unproven[dir][0], strings.Join(sortedKeys(reasons), "; ")))
					mixed = true
				}
			}
			if mixed {
				continue
			}
			found := false
			for dir := range tests {
				if len(cases[dir]) == 0 {
					continue
				}
				found = true
				if fullReasons[dir] == nil {
					fullReasons[dir] = map[string]bool{}
				}
				for reason := range reasons {
					fullReasons[dir][reason] = true
				}
				for _, test := range cases[dir] {
					selected[test.id] = true
				}
			}
			if !found || hasLinkname {
				for reason := range reasons {
					block(reason + "; manual impact review required")
				}
			}
			for f := range after.files {
				if production[path.Dir(f)] && resourceFile(f, registered) {
					resources[f] = true
				}
			}
		}
		for dir, reasons := range fullReasons {
			result.FullPackages[dir] = sortedKeys(reasons)
		}
	}
	international := map[string]map[string]bool{}
	for id := range selected {
		d := after.decls[id]
		pkg := path.Dir(d.file)
		if byPackage[pkg] == nil {
			byPackage[pkg] = map[string]bool{}
		}
		byPackage[pkg][d.name] = true
		switch plannedAccountSite(d, afterSymbols, after.accountSiteWrites) {
		case "intl":
			if international[pkg] == nil {
				international[pkg] = map[string]bool{}
			}
			international[pkg][d.name] = true
		case unresolvedAccountSite:
			blockAcc("Cannot determine AccTest account site for " + d.file + ":" + d.name +
				"; declare one site with acctest.PreCheckWithAccountSiteType and acctest.DomesticSite or acctest.IntlSite")
		}
	}
	result.InternationalCases = map[string][]string{}
	for pkg, cases := range byPackage {
		result.Packages[pkg] = sortedKeys(cases)
		if len(international[pkg]) > 0 {
			result.InternationalCases[pkg] = sortedKeys(international[pkg])
		}
	}
	for key, reasons := range result.Reasons {
		unique := map[string]bool{}
		for _, reason := range reasons {
			unique[reason] = true
		}
		result.Reasons[key] = sortedKeys(unique)
	}
	coverageBlockers, unverifiedCoverage := map[string]bool{}, map[string]bool{}
	for file, reasons := range missingCoverage {
		if !directResources[file] {
			message := "Indirectly affected resource has no runnable AccTest: " + file +
				" (selected by " + strings.Join(sortedKeys(reasons), ", ") + ")"
			unverifiedCoverage[message] = true
			continue
		}
		message := "No AccTest cases for affected resource: " + file +
			" (selected by " + strings.Join(sortedKeys(reasons), ", ") + ")"
		if addresses := entryAddresses[file]; len(addresses) > 0 {
			expected := strings.TrimSuffix(file, ".go") + "_test.go"
			message = "No AccTest cases for affected resource: " + file + " (" + strings.Join(sortedKeys(addresses), ", ") + "). Fix: Create or update " + expected + " with a runnable TestAcc case."
			candidates := map[string]bool{}
			for _, test := range after.decls {
				if path.Dir(test.file) == path.Dir(file) {
					for _, address := range test.assertedTypes {
						if addresses[address] {
							candidates[test.file+":"+test.name] = true
						}
					}
				}
			}
			if len(candidates) > 0 {
				message += " Existing assertions found in " + strings.Join(sortedKeys(candidates), ", ") + ". Move the applicable case into " + expected + " preserving its package, name and assertions, or split out dedicated coverage if the case also covers another entrypoint."
			}
		}
		coverageBlockers[message] = true
		blocked[message] = true
	}
	result.UnverifiedCoverage = sortedKeys(unverifiedCoverage)
	result.UnreferencedDeclarations = sortedKeys(unreferenced)
	result.AccOnlyBlockers = sortedKeys(accOnly)
	result.CoverageBlockers = sortedKeys(coverageBlockers)
	result.ResourceFiles, result.Blocked = sortedKeys(resources), sortedKeys(blocked)
	return result
}

func main() {
	base, head := flag.String("base", "", "comparison SHA"), flag.String("head", "", "candidate SHA")
	layoutOnly := flag.Bool("layout-only", false, "validate new service file organization without planning cloud tests")
	worktree := flag.Bool("worktree", false, "include local/untracked changes; only valid with -layout-only")
	flag.Parse()
	if *base == "" || (!*worktree && *head == "") || strings.HasPrefix(*base, "-") || strings.HasPrefix(*head, "-") || (*worktree && !*layoutOnly) {
		fmt.Fprintln(os.Stderr, "use -base <commit> -head <commit>, or -base <commit> -worktree -layout-only; see "+layoutGuide)
		os.Exit(1)
	}
	resolvedBase, resolveErr := command("rev-parse", "--verify", *base+"^{commit}")
	if resolveErr != nil {
		fmt.Fprintln(os.Stderr, "cannot establish ACC scope: comparison base is unavailable; fetch the CI base commit and retry; see "+layoutGuide)
		os.Exit(1)
	}
	*base = strings.TrimSpace(string(resolvedBase))
	diffArgs := []string{"diff", "--no-renames", "--name-only", *base}
	if !*worktree {
		diffArgs = append(diffArgs, *head)
	}
	diffArgs = append(diffArgs, "--")
	files, err := command(diffArgs...)
	if err == nil && *worktree {
		var untracked []byte
		untracked, err = command("ls-files", "--others", "--exclude-standard", "--", "alicloud/")
		files = append(append(files, '\n'), untracked...)
	}
	failedLayout := false
	emit := func(before, after *snapshot, relevant []string) error {
		issues := layoutIssues(before, after, relevant)
		if *layoutOnly {
			for _, issue := range issues {
				fmt.Fprintln(os.Stderr, issue.String())
			}
			failedLayout = len(issues) != 0
			if failedLayout {
				fmt.Fprintf(os.Stderr, "Local recheck (no cloud calls): GO111MODULE=off GOWORK=off go run scripts/ci/accscope/main.go scripts/ci/accscope/layout.go -base %s -worktree -layout-only\n", *base)
			}
			return json.NewEncoder(os.Stdout).Encode(struct {
				Issues []layoutIssue `json:"layoutIssues"`
			}{issues})
		}
		scope := selectScope(before, after, relevant)
		scope.LayoutIssues = issues
		for _, issue := range issues {
			scope.Blocked = append(scope.Blocked, issue.String())
		}
		// Module files are outside the alicloud/ snapshots: gate them here on
		// their semantic content instead of any textual change. The gate needs
		// the base/head dual-commit mode; -worktree is only valid together with
		// -layout-only (validated at startup) and -layout-only already returned
		// above, so the flag is always false here — the check stays defensive
		// against future flag combinations rather than guarding a reachable
		// path.
		if !*worktree {
			scope.Blocked = append(scope.Blocked, dependencyBlockers(*base, *head, relevant)...)
		}
		return json.NewEncoder(os.Stdout).Encode(scope)
	}
	if err == nil {
		var relevant []string
		for _, file := range strings.Split(strings.TrimSpace(string(files)), "\n") {
			if strings.HasPrefix(file, "alicloud/") || file == "go.mod" || file == "go.sum" {
				relevant = append(relevant, file)
			}
		}
		if len(relevant) == 0 {
			empty := &snapshot{decls: map[string]*declaration{}, files: map[string]bool{}, assets: map[string]string{}}
			err = emit(empty, empty, nil)
		} else {
			var before, after *snapshot
			before, err = readSnapshot(*base)
			if err == nil {
				if *worktree {
					after, err = readWorkingSnapshot()
				} else {
					after, err = readSnapshot(*head)
				}
			}
			if err == nil {
				err = emit(before, after, relevant)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot establish ACC scope:", err)
		os.Exit(1)
	}
	if failedLayout {
		os.Exit(1)
	}
}
