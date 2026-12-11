// Package ALICLOUDR001 defines an Analyzer that checks ResourceData.Set keys
// while recognizing constant strings and keys produced by ranging over string
// maps.
package ALICLOUDR001

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/providerlint/commentignore"
)

const Doc = `check for ResourceData.Set() calls using complex key arguments

String literals, constant string expressions, and identifiers defined as the
key of a range over a map with string keys are accepted.`

const analyzerName = "ALICLOUDR001"

var Analyzer = &analysis.Analyzer{
	Name: analyzerName,
	Doc:  Doc,
	Requires: []*analysis.Analyzer{
		inspect.Analyzer,
		commentignore.Analyzer,
	},
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	rangeKeys := stringMapRangeKeys(pass)
	ignorer := pass.ResultOf[commentignore.Analyzer].(*commentignore.Ignorer)
	for _, set := range resourceDataSetCalls(pass) {
		if len(set.Args) < 2 || ignorer.ShouldIgnore(analyzerName, set) {
			continue
		}
		key := set.Args[0]
		if isConstantString(pass.TypesInfo, key) || isRangeKey(pass.TypesInfo, key, rangeKeys) {
			continue
		}
		pass.Reportf(key.Pos(), "%s: ResourceData.Set() key argument should be string literal or constant, or a string map range key", analyzerName)
	}
	return nil, nil
}

func resourceDataSetCalls(pass *analysis.Pass) []*ast.CallExpr {
	var result []*ast.CallExpr
	inspector := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	inspector.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(node ast.Node) {
		call := node.(*ast.CallExpr)
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return
		}
		selection := pass.TypesInfo.Selections[selector]
		if selection == nil || selection.Obj().Name() != "Set" || !isResourceData(selection.Recv()) {
			return
		}
		result = append(result, call)
	})
	return result
}

func isResourceData(expression types.Type) bool {
	if expression == nil {
		return false
	}
	expression = types.Unalias(expression)
	if pointer, ok := expression.(*types.Pointer); ok {
		expression = types.Unalias(pointer.Elem())
	}
	named, ok := expression.(*types.Named)
	return ok && named.Obj().Pkg() != nil &&
		named.Obj().Pkg().Path() == "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema" &&
		named.Obj().Name() == "ResourceData"
}

func stringMapRangeKeys(pass *analysis.Pass) map[types.Object]struct{} {
	result := make(map[types.Object]struct{})
	inspector := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	inspector.Preorder([]ast.Node{(*ast.RangeStmt)(nil)}, func(node ast.Node) {
		rangeStatement := node.(*ast.RangeStmt)
		key, ok := rangeStatement.Key.(*ast.Ident)
		if !ok || key.Name == "_" || !isStringMap(pass.TypesInfo.TypeOf(rangeStatement.X)) {
			return
		}
		if object := objectOf(pass.TypesInfo, key); object != nil {
			result[object] = struct{}{}
		}
	})
	return result
}

func isStringMap(expression types.Type) bool {
	if expression == nil {
		return false
	}
	mapType, ok := expression.Underlying().(*types.Map)
	if !ok {
		return false
	}
	key, ok := mapType.Key().Underlying().(*types.Basic)
	return ok && key.Kind() == types.String
}

func isConstantString(info *types.Info, expression ast.Expr) bool {
	value, ok := info.Types[expression]
	if !ok || value.Value == nil || value.Type == nil {
		return false
	}
	basic, ok := value.Type.Underlying().(*types.Basic)
	return ok && (basic.Kind() == types.String || basic.Kind() == types.UntypedString)
}

func isRangeKey(info *types.Info, expression ast.Expr, rangeKeys map[types.Object]struct{}) bool {
	identifier, ok := expression.(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = rangeKeys[objectOf(info, identifier)]
	return ok
}

func objectOf(info *types.Info, identifier *ast.Ident) types.Object {
	if object := info.Defs[identifier]; object != nil {
		return object
	}
	return info.Uses[identifier]
}
