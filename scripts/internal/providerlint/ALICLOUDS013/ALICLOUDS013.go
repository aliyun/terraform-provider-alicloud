// Package ALICLOUDS013 defines an Analyzer that checks Terraform schema
// attributes for their required behavior fields.
package ALICLOUDS013

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/providerlint/commentignore"
)

const Doc = `check for schemas that are missing required behavior fields

The ALICLOUDS013 analyzer reports schemas which do not configure Computed,
Optional,
Required, RequiredForImport, or OptionalForImport as appropriate for their
Terraform plugin SDK or Framework schema type.`

const analyzerName = "ALICLOUDS013"

var Analyzer = &analysis.Analyzer{
	Name: analyzerName,
	Doc:  Doc,
	Requires: []*analysis.Analyzer{
		inspect.Analyzer,
		commentignore.Analyzer,
	},
	Run: run,
}

type schemaFamily int

const (
	schemaFamilyUnknown schemaFamily = iota
	schemaFamilySDKv2
	schemaFamilyFramework
	schemaFamilyFrameworkIdentity
)

type fileRange struct {
	start token.Pos
	end   token.Pos
}

func run(pass *analysis.Pass) (any, error) {
	ignorer := pass.ResultOf[commentignore.Analyzer].(*commentignore.Ignorer)
	var testFiles []fileRange
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			testFiles = append(testFiles, fileRange{start: file.Pos(), end: file.End()})
		}
	}

	inspector := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	inspector.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(node ast.Node) {
		literal := node.(*ast.CompositeLit)
		if withinAnyFile(literal.Pos(), testFiles) {
			return
		}
		family := schemaMapFamily(pass.TypesInfo.TypeOf(literal))
		if family == schemaFamilyUnknown {
			return
		}
		for _, element := range literal.Elts {
			keyValue, ok := element.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			fields := schemaFields(pass, keyValue.Value, family)
			if fields == nil || hasBehaviorField(fields, family) || ignorer.ShouldIgnore(analyzerName, keyValue) {
				continue
			}
			pass.Reportf(keyValue.Pos(), "%s: schema should configure one of %s", analyzerName, behaviorFields(family))
		}
	})
	return nil, nil
}

func withinAnyFile(position token.Pos, files []fileRange) bool {
	for _, file := range files {
		if file.start <= position && position <= file.end {
			return true
		}
	}
	return false
}

func schemaMapFamily(expression types.Type) schemaFamily {
	value := mapValueType(expression)
	if value == nil {
		return schemaFamilyUnknown
	}
	if family := sdkv2SchemaMapFamily(value); family != schemaFamilyUnknown {
		return family
	}
	return frameworkSchemaMapFamily(value)
}

func mapValueType(expression types.Type) types.Type {
	if expression == nil {
		return nil
	}
	mapType, ok := expression.Underlying().(*types.Map)
	if !ok {
		return nil
	}
	key, ok := mapType.Key().Underlying().(*types.Basic)
	if !ok || key.Kind() != types.String {
		return nil
	}
	return mapType.Elem()
}

func isSchemaLiteral(expression types.Type, family schemaFamily) bool {
	switch family {
	case schemaFamilySDKv2:
		return isSDKv2SchemaLiteral(expression)
	case schemaFamilyFramework, schemaFamilyFrameworkIdentity:
		return isFrameworkSchemaLiteral(expression, family)
	default:
		return false
	}
}

func namedType(expression types.Type) *types.Named {
	if expression == nil {
		return nil
	}
	expression = types.Unalias(expression)
	if pointer, ok := expression.(*types.Pointer); ok {
		expression = types.Unalias(pointer.Elem())
	}
	named, _ := expression.(*types.Named)
	return named
}

func isNamedType(expression types.Type, importPath, name string) bool {
	named := namedType(expression)
	return named != nil && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == importPath && named.Obj().Name() == name
}

func schemaFields(pass *analysis.Pass, expression ast.Expr, family schemaFamily) []ast.Expr {
	if unary, ok := expression.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		expression = unary.X
	}
	literal, ok := expression.(*ast.CompositeLit)
	if !ok || !isSchemaLiteral(pass.TypesInfo.TypeOf(literal), family) {
		return nil
	}
	fields := make([]ast.Expr, 0, len(literal.Elts))
	for _, element := range literal.Elts {
		if keyValue, ok := element.(*ast.KeyValueExpr); ok {
			fields = append(fields, keyValue.Key)
		}
	}
	return fields
}

func hasBehaviorField(fields []ast.Expr, family schemaFamily) bool {
	for _, expression := range fields {
		identifier, ok := expression.(*ast.Ident)
		if !ok {
			continue
		}
		switch identifier.Name {
		case "Required", "Optional", "Computed":
			return true
		case "RequiredForImport", "OptionalForImport":
			if family == schemaFamilySDKv2 || family == schemaFamilyFrameworkIdentity {
				return true
			}
		}
	}
	return false
}

func behaviorFields(family schemaFamily) string {
	if family == schemaFamilySDKv2 || family == schemaFamilyFrameworkIdentity {
		return "Computed, Optional, Required, RequiredForImport, or OptionalForImport"
	}
	return "Computed, Optional, or Required"
}
