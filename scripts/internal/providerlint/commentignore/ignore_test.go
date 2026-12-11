package commentignore

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func parseIgnorer(t *testing.T, src string) (*Ignorer, map[string]*ast.FuncDecl) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "a.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	result, err := run(&analysis.Pass{Fset: fset, Files: []*ast.File{file}})
	if err != nil {
		t.Fatalf("run analysis: %v", err)
	}
	ignorer, ok := result.(*Ignorer)
	if !ok {
		t.Fatalf("run returned %T, want *Ignorer", result)
	}
	funcs := map[string]*ast.FuncDecl{}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			funcs[fn.Name.Name] = fn
		}
	}
	return ignorer, funcs
}

func TestShouldIgnoreLineComment(t *testing.T) {
	ignorer, funcs := parseIgnorer(t, `package p

// lintignore: ALICLOUDR001
func lineIgnore() {}
`)
	if !ignorer.ShouldIgnore("ALICLOUDR001", funcs["lineIgnore"]) {
		t.Fatal("a line-comment lintignore must suppress the annotated declaration")
	}
}

func TestShouldIgnoreBlockComment(t *testing.T) {
	ignorer, funcs := parseIgnorer(t, `package p

/* lintignore: ALICLOUDS013, ALICLOUDR001 */
func blockIgnore() {}
`)
	for _, key := range []string{"ALICLOUDS013", "ALICLOUDR001"} {
		if !ignorer.ShouldIgnore(key, funcs["blockIgnore"]) {
			t.Fatalf("a block-comment lintignore must suppress %s", key)
		}
	}
}

func TestShouldIgnoreOnlyAnnotatedDeclaration(t *testing.T) {
	ignorer, funcs := parseIgnorer(t, `package p

// lintignore: ALICLOUDR001
func suppressed() {}

func adjacent() {}
`)
	if ignorer.ShouldIgnore("ALICLOUDR001", funcs["adjacent"]) {
		t.Fatal("a lintignore must not suppress a sibling declaration")
	}
}

func TestEmptyKeyIsDropped(t *testing.T) {
	ignorer, _ := parseIgnorer(t, `package p

// lintignore:
func keyless() {}
`)
	if len(ignorer.ignores[""]) != 0 {
		t.Fatal("an empty analyzer key must not be recorded")
	}
}
