package consistency

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
)

// parseSDKv2PossibleValues statically scans an SDKv2 schema source file for
// map[string]*schema.Schema literals and returns the enum domain declared by
// validation.StringInSlice / validation.IntInSlice (or FloatInSlice) literal
// arguments, keyed by dotted attribute path. Declarations that are not fully
// literal (constant references, helper calls, slices built at runtime) are
// skipped: the runtime ValidateFunc is opaque, so only literals are certain.
func parseSDKv2PossibleValues(source []byte) map[string][]string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", source, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	out := map[string][]string{}
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok || !isSDKv2SchemaMap(lit.Type) {
			return true
		}
		collectSchemaMapValues(lit, "", out)
		return false
	})
	if len(out) == 0 {
		return nil
	}
	return out
}

// isSDKv2SchemaMap reports whether expr is the map[string]*schema.Schema type.
func isSDKv2SchemaMap(expr ast.Expr) bool {
	m, ok := expr.(*ast.MapType)
	if !ok {
		return false
	}
	key, ok := m.Key.(*ast.Ident)
	if !ok || key.Name != "string" {
		return false
	}
	star, ok := m.Value.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Schema"
}

// collectSchemaMapValues walks one schema map literal. Nested resource schema
// maps found under an attribute's Elem are recursed into with the attribute
// name as path prefix; validators elsewhere in the attribute literal are
// attributed to the attribute itself.
func collectSchemaMapValues(lit *ast.CompositeLit, prefix string, out map[string][]string) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		keyLit, ok := kv.Key.(*ast.BasicLit)
		if !ok || keyLit.Kind != token.STRING {
			continue
		}
		name, err := strconv.Unquote(keyLit.Value)
		if err != nil || name == "" {
			continue
		}
		val, ok := kv.Value.(*ast.CompositeLit)
		if !ok {
			continue
		}
		var lists [][]string
		var nested []*ast.CompositeLit
		ast.Inspect(val, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CompositeLit:
				if node != val && isSDKv2SchemaMap(node.Type) {
					nested = append(nested, node)
					return false
				}
			case *ast.CallExpr:
				if vals := inSliceLiteral(node); vals != nil {
					lists = append(lists, vals)
				}
			}
			return true
		})
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		if len(lists) == 1 {
			out[path] = lists[0]
		}
		for _, nl := range nested {
			collectSchemaMapValues(nl, path, out)
		}
	}
}

// inSliceLiteral returns the literal values of a validation StringInSlice /
// IntInSlice / FloatInSlice call whose first argument is a slice literal of
// basic literals. Any non-literal element makes the whole list unknown.
func inSliceLiteral(call *ast.CallExpr) []string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	switch sel.Sel.Name {
	case "StringInSlice", "IntInSlice", "FloatInSlice":
	default:
		return nil
	}
	if len(call.Args) == 0 {
		return nil
	}
	arg := call.Args[0]
	if unary, ok := arg.(*ast.UnaryExpr); ok {
		arg = unary.X
	}
	lit, ok := arg.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(lit.Elts))
	for _, elt := range lit.Elts {
		basic, ok := elt.(*ast.BasicLit)
		if !ok {
			return nil
		}
		switch basic.Kind {
		case token.STRING:
			s, err := strconv.Unquote(basic.Value)
			if err != nil {
				return nil
			}
			out = append(out, s)
		case token.INT, token.FLOAT:
			out = append(out, basic.Value)
		default:
			return nil
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
