// Deterministic diff-scoped Go AST guard for high-signal Provider defects.
// Uses only the Go standard library and never compiles Provider packages.
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const ignoreMarker = "static-defect-guard:ignore"

type finding struct {
	File    string
	Line    int
	Rule    string
	Message string
}

func main() {
	base := flag.String("base", os.Getenv("DIFF_BASE"), "Git base revision for diff scoping")
	head := flag.String("head", os.Getenv("DIFF_HEAD"), "Git head revision for diff scoping")
	allFiles := flag.Bool("all-files", false, "Scan all Go files under alicloud/ from the working tree (ignores git diff)")
	flag.Parse()

	var (
		findings []finding
		err      error
	)
	switch {
	case *allFiles:
		findings, err = scanAllWorkingTree("alicloud")
	case flag.NArg() > 0:
		findings, err = scanExplicitFiles(flag.Args())
	default:
		if strings.TrimSpace(*base) == "" || strings.TrimSpace(*head) == "" {
			fmt.Fprintln(os.Stderr, "staticdefect: -base and -head (or DIFF_BASE/DIFF_HEAD) are required")
			os.Exit(2)
		}
		findings, err = scanGitDiff(*base, *head)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "staticdefect: %v\n", err)
		os.Exit(2)
	}

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		if findings[i].Rule != findings[j].Rule {
			return findings[i].Rule < findings[j].Rule
		}
		return findings[i].Message < findings[j].Message
	})

	if len(findings) == 0 {
		fmt.Println("staticdefect: 0 issues found.")
		return
	}

	ghActions := os.Getenv("GITHUB_ACTIONS") == "true"
	for _, f := range findings {
		if ghActions {
			fmt.Printf("::error file=%s,line=%d,title=%s::%s\n", f.File, f.Line, f.Rule, f.Message)
		} else {
			fmt.Printf("%s:%d: [%s] %s\n", f.File, f.Line, f.Rule, f.Message)
		}
	}
	fmt.Fprintf(os.Stderr, "staticdefect: found %d deterministic defect(s). Fix them or add // %s <reason>.\n", len(findings), ignoreMarker)
	os.Exit(1)
}

func scanAllWorkingTree(root string) ([]finding, error) {
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(p, ".go") {
			files = append(files, filepath.ToSlash(p))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return scanExplicitFiles(files)
}

func scanExplicitFiles(files []string) ([]finding, error) {
	var out []finding
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		fsFound, err := analyzeFile(filepath.ToSlash(file), src, nil)
		if err != nil {
			// Skip files that fail to parse (compiler checks handle syntax errors).
			continue
		}
		out = append(out, fsFound...)
	}
	return out, nil
}

func scanGitDiff(base, head string) ([]finding, error) {
	addedByFile, err := gitAddedLines(base, head)
	if err != nil {
		return nil, err
	}
	var files []string
	for f := range addedByFile {
		files = append(files, f)
	}
	sort.Strings(files)

	var out []finding
	for _, file := range files {
		added := addedByFile[file]
		if len(added) == 0 {
			continue
		}
		src, err := gitShow(head, file)
		if err != nil {
			return nil, fmt.Errorf("read %s at %s: %w", file, head, err)
		}
		fsFound, err := analyzeFile(file, src, added)
		if err != nil {
			// Let Go compiler/vet report syntax errors rather than failing the guard.
			continue
		}
		out = append(out, fsFound...)
	}
	return out, nil
}

func gitShow(rev, file string) ([]byte, error) {
	cmd := exec.Command("git", "show", rev+":"+file)
	return cmd.Output()
}

func gitAddedLines(base, head string) (map[string]map[int]bool, error) {
	cmd := exec.Command(
		"git",
		"-c", "core.quotepath=false",
		"diff",
		"--unified=0",
		"--no-color",
		"--no-ext-diff",
		"--src-prefix=a/",
		"--dst-prefix=b/",
		"--inter-hunk-context=0",
		"--diff-filter=ACMR",
		base, head,
		"--", "alicloud/",
	)
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff %s..%s: %w", base, head, err)
	}
	return parseUnifiedDiffAddedLines(raw)
}

func parseUnifiedDiffAddedLines(diff []byte) (map[string]map[int]bool, error) {
	result := make(map[string]map[int]bool)
	scanner := bufio.NewScanner(bytes.NewReader(diff))
	// Increase buffer for very long lines in generated or JSON-heavy Go files.
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var currentFile string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "+++ b/") {
			path := strings.TrimPrefix(line, "+++ b/")
			if strings.HasPrefix(path, "alicloud/") && strings.HasSuffix(path, ".go") {
				currentFile = path
			} else {
				currentFile = ""
			}
			continue
		}
		if strings.HasPrefix(line, "+++ ") {
			currentFile = ""
			continue
		}
		if currentFile == "" || !strings.HasPrefix(line, "@@ ") {
			continue
		}
		start, count, ok := parseHunkNewRange(line)
		if !ok || count == 0 {
			continue
		}
		set := result[currentFile]
		if set == nil {
			set = make(map[int]bool)
			result[currentFile] = set
		}
		for i := 0; i < count; i++ {
			set[start+i] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan git diff: %w", err)
	}
	return result, nil
}

// parseHunkNewRange parses "+start[,count]" from a unified diff header "@@ -a,b +c,d @@".
func parseHunkNewRange(header string) (int, int, bool) {
	plusIdx := strings.Index(header, " +")
	if plusIdx < 0 {
		return 0, 0, false
	}
	rest := header[plusIdx+2:]
	endIdx := strings.IndexAny(rest, " @")
	if endIdx >= 0 {
		rest = rest[:endIdx]
	}
	if comma := strings.IndexByte(rest, ','); comma >= 0 {
		start, err1 := strconv.Atoi(rest[:comma])
		count, err2 := strconv.Atoi(rest[comma+1:])
		if err1 != nil || err2 != nil {
			return 0, 0, false
		}
		return start, count, true
	}
	start, err := strconv.Atoi(rest)
	if err != nil {
		return 0, 0, false
	}
	return start, 1, true
}

func lineOf(fset *token.FileSet, pos token.Pos) int {
	return fset.PositionFor(pos, false).Line
}

// analyzeFile runs all deterministic rules on a single Go file.
// When addedLines is non-nil, only defects anchored on an added line are reported.
func analyzeFile(filename string, src []byte, addedLines map[int]bool) ([]finding, error) {
	if strings.HasSuffix(filename, "_test.go") {
		return nil, nil
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	ignored := buildIgnoredLines(fset, file, src)
	inScope := func(line int) bool {
		if line <= 0 || ignored[line] {
			return false
		}
		if addedLines == nil {
			return true
		}
		return addedLines[line]
	}

	var findings []finding
	findings = append(findings, checkSchemaKeyNotFound(filename, fset, file, inScope)...)
	findings = append(findings, checkSchemaContradiction(filename, fset, file, addedLines, ignored)...)
	findings = append(findings, checkNonRetryableNilError(filename, fset, file, inScope)...)
	return findings, nil
}

// buildIgnoredLines honors `// static-defect-guard:ignore <reason>`.
// Trailing inline comments ignore only their own line; standalone comment lines ignore only the next line.
func buildIgnoredLines(fset *token.FileSet, file *ast.File, src []byte) map[int]bool {
	ignored := make(map[int]bool)
	srcLines := strings.Split(string(src), "\n")
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			idx := strings.Index(c.Text, ignoreMarker)
			if idx < 0 {
				continue
			}
			after := strings.TrimSpace(strings.TrimSuffix(c.Text[idx+len(ignoreMarker):], "*/"))
			if after == "" {
				continue
			}
			pos := fset.PositionFor(c.Pos(), false)
			if pos.Line <= 0 || pos.Line > len(srcLines) {
				continue
			}
			lineText := srcLines[pos.Line-1]
			col := pos.Column - 1
			if col > len(lineText) {
				col = len(lineText)
			}
			if col < 0 {
				col = 0
			}
			if strings.TrimSpace(lineText[:col]) != "" {
				// Inline trailing comment: ignore only this line.
				ignored[pos.Line] = true
			} else {
				// Standalone comment line: ignore only the immediately following line.
				ignored[pos.Line+1] = true
			}
		}
	}
	return ignored
}

// -----------------------------------------------------------------------------
// Rule 1: SCHEMA_KEY_NOT_FOUND
// -----------------------------------------------------------------------------

var resourceDataKeyMethods = map[string]bool{
	"Get":         true,
	"GetOk":       true,
	"GetOkExists": true,
	"HasChange":   true,
	"HasChanges":  true,
	"GetChange":   true,
	"Set":         true,
}

func checkSchemaKeyNotFound(filename string, fset *token.FileSet, file *ast.File, inScope func(int) bool) []finding {
	schemaMap, schemaKeys, ok := extractSingleTopLevelSchema(file)
	if !ok {
		return nil
	}

	var findings []finding
	// Verify top-level schema constraint keys (ConflictsWith / ExactlyOneOf / AtLeastOneOf / RequiredWith).
	for _, entry := range schemaMap.Elts {
		entryKV, ok := entry.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		attrComp, ok := unwrapSchemaLiteral(entryKV.Value)
		if !ok {
			continue
		}
		for _, field := range attrComp.Elts {
			kv, ok := field.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			keyID, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			switch keyID.Name {
			case "ConflictsWith", "ExactlyOneOf", "AtLeastOneOf", "RequiredWith":
			default:
				continue
			}
			sliceLit, ok := kv.Value.(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, elem := range sliceLit.Elts {
				lit, ok := elem.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				rawKey, err := strconv.Unquote(lit.Value)
				if err != nil {
					continue
				}
				line := lineOf(fset, lit.Pos())
				if !inScope(line) {
					continue
				}
				topKey := rawKey
				if dot := strings.IndexByte(rawKey, '.'); dot >= 0 {
					topKey = rawKey[:dot]
				}
				if topKey == "id" || schemaKeys[topKey] {
					continue
				}
				hint := ""
				if match := findCaseInsensitiveMatch(topKey, schemaKeys); match != "" {
					hint = fmt.Sprintf(" (did you mean %q?)", match)
				}
				findings = append(findings, finding{
					File:    filename,
					Line:    line,
					Rule:    "SCHEMA_KEY_NOT_FOUND",
					Message: fmt.Sprintf("%s references top-level key %q which is not declared in this file's Schema%s", keyID.Name, topKey, hint),
				})
			}
		}
	}

	// Collect *ast.Object for every *schema.ResourceData / *schema.ResourceDiff parameter
	// across both top-level functions and inline FuncLits (e.g., inline CustomizeDiff).
	paramObjs := make(map[*ast.Object]bool)
	ast.Inspect(file, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Type != nil && fn.Type.Params != nil {
				collectResourceDataParamObjs(fn.Type.Params, paramObjs)
			}
		case *ast.FuncLit:
			if fn.Type != nil && fn.Type.Params != nil {
				collectResourceDataParamObjs(fn.Type.Params, paramObjs)
			}
		}
		return true
	})
	if len(paramObjs) == 0 {
		return findings
	}

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !resourceDataKeyMethods[sel.Sel.Name] {
			return true
		}
		recv, ok := sel.X.(*ast.Ident)
		if !ok || recv.Obj == nil || !paramObjs[recv.Obj] {
			return true
		}

		argIndices := []int{0}
		if sel.Sel.Name == "HasChanges" {
			argIndices = make([]int, len(call.Args))
			for i := range call.Args {
				argIndices[i] = i
			}
		}

		for _, idx := range argIndices {
			if idx >= len(call.Args) {
				continue
			}
			lit, ok := call.Args[idx].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			rawKey, err := strconv.Unquote(lit.Value)
			if err != nil {
				continue
			}
			line := lineOf(fset, lit.Pos())
			if !inScope(line) {
				continue
			}
			topKey := rawKey
			if dot := strings.IndexByte(rawKey, '.'); dot >= 0 {
				topKey = rawKey[:dot]
			}
			if topKey == "id" || schemaKeys[topKey] {
				continue
			}
			hint := ""
			if match := findCaseInsensitiveMatch(topKey, schemaKeys); match != "" {
				hint = fmt.Sprintf(" (did you mean %q?)", match)
			}
			findings = append(findings, finding{
				File:    filename,
				Line:    line,
				Rule:    "SCHEMA_KEY_NOT_FOUND",
				Message: fmt.Sprintf("%s.%s(%q) references top-level key %q which is not declared in this file's Schema%s", recv.Name, sel.Sel.Name, rawKey, topKey, hint),
			})
		}
		return true
	})
	return findings
}

// extractSingleTopLevelSchema finds the single top-level resource or data-source
// definition in a file (`func resource*` / `func dataSource*` returning `*schema.Resource`
// via a direct `&schema.Resource{Schema: map[string]*schema.Schema{...}}` literal).
// Returns ok=false if the file has 0 or >1 definitions, or if Schema is built dynamically.
func extractSingleTopLevelSchema(file *ast.File) (*ast.CompositeLit, map[string]bool, bool) {
	type found struct {
		schemaMap *ast.CompositeLit
		keys      map[string]bool
	}
	var matches []found
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || !returnsSchemaResource(fn.Type) {
			continue
		}
		lower := strings.ToLower(fn.Name.Name)
		if !strings.HasPrefix(lower, "resource") && !strings.HasPrefix(lower, "datasource") {
			continue
		}
		schemaMap, keys, ok := extractReturnedResourceSchema(fn.Body)
		if !ok {
			// Dynamic schema construction or mutation — bail out for this file.
			return nil, nil, false
		}
		matches = append(matches, found{schemaMap: schemaMap, keys: keys})
	}
	if len(matches) != 1 || len(matches[0].keys) == 0 {
		return nil, nil, false
	}
	return matches[0].schemaMap, matches[0].keys, true
}

func unwrapSchemaLiteral(expr ast.Expr) (*ast.CompositeLit, bool) {
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		expr = unary.X
	}
	comp, ok := expr.(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	// Inside `map[string]*schema.Schema{ "k": { ... } }`, comp.Type may be nil (elided).
	if comp.Type == nil || isSelector(comp.Type, "schema", "Schema") {
		return comp, true
	}
	return nil, false
}

func returnsSchemaResource(ft *ast.FuncType) bool {
	if ft == nil || ft.Results == nil || len(ft.Results.List) != 1 {
		return false
	}
	star, ok := ft.Results.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	return isSelector(star.X, "schema", "Resource")
}

func extractReturnedResourceSchema(body *ast.BlockStmt) (*ast.CompositeLit, map[string]bool, bool) {
	if len(body.List) != 1 {
		return nil, nil, false
	}
	ret, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, nil, false
	}
	unary, ok := ret.Results[0].(*ast.UnaryExpr)
	if !ok || unary.Op != token.AND {
		return nil, nil, false
	}
	comp, ok := unary.X.(*ast.CompositeLit)
	if !ok || !isSelector(comp.Type, "schema", "Resource") {
		return nil, nil, false
	}
	for _, elt := range comp.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		keyIdent, ok := kv.Key.(*ast.Ident)
		if !ok || keyIdent.Name != "Schema" {
			continue
		}
		schemaMap, ok := kv.Value.(*ast.CompositeLit)
		if !ok {
			return nil, nil, false
		}
		keys := make(map[string]bool, len(schemaMap.Elts))
		for _, entry := range schemaMap.Elts {
			entryKV, ok := entry.(*ast.KeyValueExpr)
			if !ok {
				return nil, nil, false
			}
			lit, ok := entryKV.Key.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return nil, nil, false
			}
			k, err := strconv.Unquote(lit.Value)
			if err != nil {
				return nil, nil, false
			}
			keys[k] = true
		}
		return schemaMap, keys, true
	}
	return nil, nil, false
}

func collectResourceDataParamObjs(params *ast.FieldList, out map[*ast.Object]bool) {
	for _, field := range params.List {
		star, ok := field.Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		if isSelector(star.X, "schema", "ResourceData") || isSelector(star.X, "schema", "ResourceDiff") {
			for _, id := range field.Names {
				if id.Name != "_" && id.Obj != nil {
					out[id.Obj] = true
				}
			}
		}
	}
}

func findCaseInsensitiveMatch(target string, keys map[string]bool) string {
	lowerTarget := strings.ToLower(strings.ReplaceAll(target, "_", ""))
	var candidates []string
	for k := range keys {
		if strings.ToLower(strings.ReplaceAll(k, "_", "")) == lowerTarget {
			candidates = append(candidates, k)
		}
	}
	sort.Strings(candidates)
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

// -----------------------------------------------------------------------------
// Rule 2: SCHEMA_CONTRADICTION
// -----------------------------------------------------------------------------

type triState int

const (
	triUnknown triState = iota
	triFalse
	triTrue
)

func checkSchemaContradiction(filename string, fset *token.FileSet, file *ast.File, addedLines, ignored map[int]bool) []finding {
	var findings []finding
	visited := make(map[*ast.CompositeLit]bool)

	checkLit := func(comp *ast.CompositeLit) {
		if comp == nil || visited[comp] {
			return
		}
		visited[comp] = true

		var (
			required, optional, computed             triState
			requiredLine, optionalLine, computedLine int
			typeName                                 string
			typeLine                                 int
			elemExpr                                 ast.Expr
			nilElemLine                              int
			defaultLine, defaultFuncLine             int
			validateLine                             int
			conflictsLine                            int
		)

		for _, elt := range comp.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			line := lineOf(fset, kv.Pos())
			switch key.Name {
			case "Type":
				if sel, ok := kv.Value.(*ast.SelectorExpr); ok && isIdent(sel.X, "schema") {
					typeName = sel.Sel.Name
					typeLine = line
				}
			case "Elem":
				if isNilIdent(kv.Value) {
					nilElemLine = line
				} else {
					elemExpr = kv.Value
				}
			case "Required":
				required = evalBoolLiteral(kv.Value)
				requiredLine = line
			case "Optional":
				optional = evalBoolLiteral(kv.Value)
				optionalLine = line
			case "Computed":
				computed = evalBoolLiteral(kv.Value)
				computedLine = line
			case "Default":
				if !isNilIdent(kv.Value) {
					defaultLine = line
				}
			case "DefaultFunc":
				if !isNilIdent(kv.Value) {
					defaultFuncLine = line
				}
			case "ValidateFunc", "ValidateDiagFunc":
				if !isNilIdent(kv.Value) {
					validateLine = line
				}
			case "ConflictsWith", "ExactlyOneOf", "AtLeastOneOf":
				if isNonEmptySliceLit(kv.Value) {
					conflictsLine = line
				}
			}
		}

		// Anchor each contradiction strictly on one of its specific participating field lines.
		// When diff-scoped, select a participating field line that is both newly added and not ignored.
		emit := func(msg string, fieldLines ...int) {
			chosen := 0
			for _, l := range fieldLines {
				if l <= 0 || ignored[l] {
					continue
				}
				if addedLines != nil && !addedLines[l] {
					continue
				}
				chosen = l
				break
			}
			if chosen == 0 {
				return
			}
			findings = append(findings, finding{
				File:    filename,
				Line:    chosen,
				Rule:    "SCHEMA_CONTRADICTION",
				Message: msg,
			})
		}

		if (typeName == "TypeList" || typeName == "TypeSet") && elemExpr == nil {
			emit(fmt.Sprintf("schema.Schema has Type: schema.%s without Elem (fails SDK InternalValidate)", typeName), typeLine, nilElemLine)
		}
		if required == triTrue && optional == triTrue {
			emit("schema.Schema sets both Required: true and Optional: true (fails SDK InternalValidate)", requiredLine, optionalLine)
		}
		if required == triTrue && computed == triTrue {
			emit("schema.Schema sets both Required: true and Computed: true (fails SDK InternalValidate)", requiredLine, computedLine)
		}
		if required == triTrue && defaultLine > 0 {
			emit("schema.Schema sets Default on a Required: true attribute (fails SDK InternalValidate)", defaultLine, requiredLine)
		}
		// SDK v2.40.1 rejects Default on any Computed: true attribute (even when Optional: true).
		if computed == triTrue && defaultLine > 0 {
			emit("schema.Schema sets Default on a Computed: true attribute (fails SDK InternalValidate)", defaultLine, computedLine)
		}
		// Computed-only (Computed: true and Optional is explicitly omitted or false; skip if Optional is a non-literal expression).
		if computed == triTrue && optional != triTrue && (optional == triFalse || !hasField(comp, "Optional")) {
			if defaultFuncLine > 0 {
				emit("schema.Schema sets DefaultFunc on a Computed-only attribute without Optional: true (fails SDK InternalValidate)", defaultFuncLine, computedLine, optionalLine)
			}
			if validateLine > 0 {
				emit("schema.Schema sets ValidateFunc/ValidateDiagFunc on a Computed-only attribute without Optional: true (fails SDK InternalValidate)", validateLine, computedLine, optionalLine)
			}
			if conflictsLine > 0 {
				emit("schema.Schema sets ConflictsWith/ExactlyOneOf/AtLeastOneOf on a Computed-only attribute without Optional: true (fails SDK InternalValidate)", conflictsLine, computedLine, optionalLine)
			}
		}
	}

	ast.Inspect(file, func(n ast.Node) bool {
		comp, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		if isSelector(comp.Type, "schema", "Schema") {
			checkLit(comp)
			return true
		}
		if isSchemaMapType(comp.Type) {
			for _, elt := range comp.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if inner, ok := unwrapSchemaLiteral(kv.Value); ok {
					checkLit(inner)
				}
			}
		}
		return true
	})
	return findings
}

func isNonEmptySliceLit(expr ast.Expr) bool {
	comp, ok := expr.(*ast.CompositeLit)
	return ok && len(comp.Elts) > 0
}

func isSchemaMapType(expr ast.Expr) bool {
	mt, ok := expr.(*ast.MapType)
	if !ok {
		return false
	}
	if !isIdent(mt.Key, "string") {
		return false
	}
	star, ok := mt.Value.(*ast.StarExpr)
	return ok && isSelector(star.X, "schema", "Schema")
}

func hasField(comp *ast.CompositeLit, fieldName string) bool {
	for _, elt := range comp.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == fieldName {
				return true
			}
		}
	}
	return false
}

func evalBoolLiteral(expr ast.Expr) triState {
	id, ok := expr.(*ast.Ident)
	if !ok {
		return triUnknown
	}
	switch id.Name {
	case "true":
		return triTrue
	case "false":
		return triFalse
	default:
		return triUnknown
	}
}

// -----------------------------------------------------------------------------
// Rule 3: NON_RETRYABLE_NIL_ERROR
// -----------------------------------------------------------------------------

func checkNonRetryableNilError(filename string, fset *token.FileSet, file *ast.File, inScope func(int) bool) []finding {
	var findings []finding

	// Pattern A: direct NonRetryableError(nil) or RetryableError(nil).
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		methodName, ok := retryErrorWrapperName(call.Fun)
		if !ok {
			return true
		}
		if isNilIdent(call.Args[0]) {
			line := lineOf(fset, call.Pos())
			if inScope(line) {
				findings = append(findings, finding{
					File:    filename,
					Line:    line,
					Rule:    "NON_RETRYABLE_NIL_ERROR",
					Message: fmt.Sprintf("%s(nil) wraps a nil error (SDK retry converts nil into a generic nil-error failure and loses the original error)", methodName),
				})
			}
		}
		return true
	})

	// Pattern B: inside `if innerErr != nil { ... return NonRetryableError(outerErr) }`
	// where outerErr (tracked by *ast.Object to prevent shadowing false positives)
	// was already proved nil in the enclosing block and not reassigned.
	// Any variable mutated by a nested closure is excluded conservatively.
	closureMutated := collectClosureMutatedObjs(file)
	ast.Inspect(file, func(n ast.Node) bool {
		block, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		knownNil := make(map[*ast.Object]bool)
		for _, stmt := range block.List {
			if ifStmt, ok := stmt.(*ast.IfStmt); ok {
				if innerIdent, ok := notNilCheckIdent(ifStmt.Cond); ok && ifStmt.Body != nil {
					bodyKnownNil := make(map[*ast.Object]bool, len(knownNil))
					for obj, v := range knownNil {
						if !closureMutated[obj] {
							bodyKnownNil[obj] = v
						}
					}
					if ifStmt.Init != nil {
						invalidateAssignedObjs(ifStmt.Init, bodyKnownNil)
					}
					findings = append(findings, checkIfBodyForKnownNilRetryWrap(filename, fset, ifStmt.Body, innerIdent, bodyKnownNil, inScope)...)
				}
			}
			updateKnownNilState(stmt, knownNil, closureMutated)
		}
		return true
	})

	return findings
}

// collectClosureMutatedObjs finds outer-scope variables written (or addressed via &) inside any FuncLit.
func collectClosureMutatedObjs(file *ast.File) map[*ast.Object]bool {
	mutated := make(map[*ast.Object]bool)
	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncLit)
		if !ok || fn.Body == nil {
			return true
		}
		localObjs := make(map[*ast.Object]bool)
		if fn.Type != nil {
			collectFieldListObjs(fn.Type.Params, localObjs)
			collectFieldListObjs(fn.Type.Results, localObjs)
		}
		ast.Inspect(fn.Body, func(inner ast.Node) bool {
			switch x := inner.(type) {
			case *ast.AssignStmt:
				if x.Tok == token.DEFINE {
					for _, lhs := range x.Lhs {
						if id, ok := lhs.(*ast.Ident); ok && id.Obj != nil {
							if decl, ok := id.Obj.Decl.(*ast.AssignStmt); ok && decl == x {
								localObjs[id.Obj] = true
							}
						}
					}
				}
			case *ast.ValueSpec:
				for _, id := range x.Names {
					if id.Obj != nil {
						localObjs[id.Obj] = true
					}
				}
			case *ast.RangeStmt:
				if x.Tok == token.DEFINE {
					if id, ok := x.Key.(*ast.Ident); ok && id.Obj != nil {
						localObjs[id.Obj] = true
					}
					if id, ok := x.Value.(*ast.Ident); ok && id.Obj != nil {
						localObjs[id.Obj] = true
					}
				}
			}
			return true
		})
		ast.Inspect(fn.Body, func(inner ast.Node) bool {
			switch x := inner.(type) {
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					if id, ok := lhs.(*ast.Ident); ok && id.Obj != nil && !localObjs[id.Obj] {
						mutated[id.Obj] = true
					}
				}
			case *ast.UnaryExpr:
				if x.Op == token.AND {
					if id, ok := x.X.(*ast.Ident); ok && id.Obj != nil && !localObjs[id.Obj] {
						mutated[id.Obj] = true
					}
				}
			}
			return true
		})
		return true
	})
	return mutated
}

func collectFieldListObjs(fl *ast.FieldList, out map[*ast.Object]bool) {
	if fl == nil {
		return
	}
	for _, f := range fl.List {
		for _, id := range f.Names {
			if id.Obj != nil {
				out[id.Obj] = true
			}
		}
	}
}

func checkIfBodyForKnownNilRetryWrap(filename string, fset *token.FileSet, body *ast.BlockStmt, innerIdent *ast.Ident, outerKnownNil map[*ast.Object]bool, inScope func(int) bool) []finding {
	if len(outerKnownNil) == 0 {
		return nil
	}
	localNil := make(map[*ast.Object]bool, len(outerKnownNil))
	for obj, v := range outerKnownNil {
		if obj != innerIdent.Obj && v {
			localNil[obj] = true
		}
	}

	var findings []finding
	for _, stmt := range body.List {
		if ret, ok := stmt.(*ast.ReturnStmt); ok {
			for _, res := range ret.Results {
				call, ok := res.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					continue
				}
				methodName, ok := retryErrorWrapperName(call.Fun)
				if !ok {
					continue
				}
				argID, ok := call.Args[0].(*ast.Ident)
				if !ok || argID.Obj == nil || !localNil[argID.Obj] {
					continue
				}
				line := lineOf(fset, call.Pos())
				if inScope(line) {
					findings = append(findings, finding{
						File:    filename,
						Line:    line,
						Rule:    "NON_RETRYABLE_NIL_ERROR",
						Message: fmt.Sprintf("inside `if %s != nil`, %s(%s) wraps %q which is already known to be nil (did you mean %q?)", innerIdent.Name, methodName, argID.Name, argID.Name, innerIdent.Name),
					})
				}
			}
		}
		invalidateAssignedObjs(stmt, localNil)
	}
	return findings
}

func updateKnownNilState(stmt ast.Stmt, knownNil, closureMutated map[*ast.Object]bool) {
	switch s := stmt.(type) {
	case *ast.IfStmt:
		if s.Init != nil {
			invalidateAssignedObjs(s.Init, knownNil)
		}
		if errIdent, ok := notNilCheckIdent(s.Cond); ok && errIdent.Obj != nil && s.Else == nil && blockAlwaysExits(s.Body) {
			if !declaredInInit(s.Init, errIdent.Obj) && !closureMutated[errIdent.Obj] {
				knownNil[errIdent.Obj] = true
				return
			}
		}
		invalidateAssignedObjs(s, knownNil)
	case *ast.AssignStmt:
		for i, lhs := range s.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok || id.Obj == nil {
				continue
			}
			if i < len(s.Rhs) && isNilIdent(s.Rhs[i]) && !closureMutated[id.Obj] {
				knownNil[id.Obj] = true
			} else {
				delete(knownNil, id.Obj)
			}
		}
		for _, rhs := range s.Rhs {
			invalidateAssignedObjs(rhs, knownNil)
		}
	case *ast.DeclStmt:
		gen, ok := s.Decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			return
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, id := range vs.Names {
				if id.Obj == nil {
					continue
				}
				if len(vs.Values) == 0 {
					if typeID, ok := vs.Type.(*ast.Ident); ok && typeID.Name == "error" && !closureMutated[id.Obj] {
						knownNil[id.Obj] = true
					}
				} else if i < len(vs.Values) && isNilIdent(vs.Values[i]) && !closureMutated[id.Obj] {
					knownNil[id.Obj] = true
				} else {
					delete(knownNil, id.Obj)
				}
			}
			for _, val := range vs.Values {
				invalidateAssignedObjs(val, knownNil)
			}
		}
	default:
		invalidateAssignedObjs(stmt, knownNil)
	}
}

func declaredInInit(init ast.Stmt, obj *ast.Object) bool {
	assign, ok := init.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE {
		return false
	}
	for _, lhs := range assign.Lhs {
		if id, ok := lhs.(*ast.Ident); ok && id.Obj == obj {
			// Check whether this identifier's declaration site is this init statement.
			if declField, ok := obj.Decl.(*ast.AssignStmt); ok && declField == assign {
				return true
			}
		}
	}
	return false
}

func invalidateAssignedObjs(node ast.Node, knownNil map[*ast.Object]bool) {
	if node == nil || len(knownNil) == 0 {
		return
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Obj != nil {
					delete(knownNil, id.Obj)
				}
			}
		case *ast.ValueSpec:
			for _, id := range x.Names {
				if id.Obj != nil {
					delete(knownNil, id.Obj)
				}
			}
		case *ast.UnaryExpr:
			// Taking address `&err` could mutate it via pointer.
			if x.Op == token.AND {
				if id, ok := x.X.(*ast.Ident); ok && id.Obj != nil {
					delete(knownNil, id.Obj)
				}
			}
		}
		return true
	})
}

func blockAlwaysExits(block *ast.BlockStmt) bool {
	if block == nil || len(block.List) == 0 {
		return false
	}
	last := block.List[len(block.List)-1]
	switch s := last.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return s.Tok == token.BREAK || s.Tok == token.CONTINUE
	case *ast.IfStmt:
		return s.Else != nil && blockAlwaysExits(s.Body) && stmtAlwaysExits(s.Else)
	default:
		return false
	}
}

func stmtAlwaysExits(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		return blockAlwaysExits(s)
	case *ast.IfStmt:
		return s.Else != nil && blockAlwaysExits(s.Body) && stmtAlwaysExits(s.Else)
	default:
		return false
	}
}

func notNilCheckIdent(expr ast.Expr) (*ast.Ident, bool) {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return nil, false
	}
	if id, ok := bin.X.(*ast.Ident); ok && isNilIdent(bin.Y) {
		return id, true
	}
	if id, ok := bin.Y.(*ast.Ident); ok && isNilIdent(bin.X) {
		return id, true
	}
	return nil, false
}

func retryErrorWrapperName(expr ast.Expr) (string, bool) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	if sel.Sel.Name != "NonRetryableError" && sel.Sel.Name != "RetryableError" {
		return "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", false
	}
	if pkg.Name == "resource" || pkg.Name == "retry" {
		return pkg.Name + "." + sel.Sel.Name, true
	}
	return "", false
}

// -----------------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------------

func isSelector(expr ast.Expr, pkg, name string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	return isIdent(sel.X, pkg)
}

func isIdent(expr ast.Expr, name string) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == name
}

func isNilIdent(expr ast.Expr) bool {
	return isIdent(expr, "nil")
}
