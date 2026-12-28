//nolint:all
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/ioutil"
	"maps"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/frameworkschema"
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/splitlayout"
	log "github.com/sirupsen/logrus"
	"github.com/waigani/diffparser"
)

func init() {
	customFormatter := new(log.TextFormatter)
	customFormatter.FullTimestamp = true
	customFormatter.TimestampFormat = "2006-01-02 15:04:05"
	customFormatter.DisableTimestamp = false
	customFormatter.DisableColors = false
	customFormatter.ForceColors = true
	log.SetFormatter(customFormatter)
	log.SetOutput(os.Stdout)
	log.SetLevel(log.DebugLevel)
}

var (
	fileNames    = flag.String("fileNames", "", "the files to check diff")
	diffBase     = flag.String("base", os.Getenv("DIFF_BASE"), "base commit of the complete change range")
	diffHead     = flag.String("head", os.Getenv("DIFF_HEAD"), "head commit of the complete change range")
	resourceName = flag.String("resource", "", "directly specify a resource name to check (e.g., alicloud_ecs_instance)")
)

func main() {
	exitCode := 0
	flag.Parse()
	var err error
	*diffBase, *diffHead, err = resolveRevisions(*diffBase, *diffHead)
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}

	// Mode 1: Direct resource name check (for local use)
	if resourceName != nil && len(*resourceName) > 0 {
		log.Infof("==> Checking resource: %s", *resourceName)
		if !checkSingleResource(*resourceName) {
			exitCode = 1
		}
		os.Exit(exitCode)
	}

	// Mode 2: Diff file check (for CI/CD)
	if fileNames != nil && len(*fileNames) == 0 {
		log.Warningf("the diff file is empty")
		return
	}
	byt, err := ioutil.ReadFile(*fileNames)
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}
	diff, err := diffparser.Parse(string(byt))
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}
	fileRegex := regexp.MustCompile("alicloud/(resource|data_source)[0-9a-zA-Z_]*.go")
	fileTestRegex := regexp.MustCompile("alicloud/(resource|data_source)[0-9a-zA-Z_]*_test.go")
	for _, file := range diff.Files {
		fmt.Println()
		if fileRegex.MatchString(file.NewName) {
			if fileTestRegex.MatchString(file.NewName) {
				continue
			}
			base := strings.TrimSuffix(strings.Split(file.NewName, "/")[1], ".go")
			// The pre-split flat layout also holds data sources, and both
			// kinds carry a schema the AST parsers can compare.
			kind, legacyStem := "resource", "resource_"
			resName := strings.TrimPrefix(base, "resource_")
			if strings.HasPrefix(base, "data_source_") {
				kind, legacyStem = "data source", "data_source_"
				resName = strings.TrimPrefix(base, "data_source_")
			}
			log.Infof("==> Checking %s %s breaking change...", kind, resName)

			if !checkBreakingChange(file.NewName, resName, legacyStem, *diffBase, *diffHead) {
				exitCode = 1
			}
		} else if product, stem, isTest, ok := splitlayout.IsSplitSource(file.NewName); ok {
			if isTest {
				continue
			}
			resolved, err := splitlayout.Resolve(product, stem)
			if err != nil {
				log.Warnf("fail to resolve split-layout file %s. Error: %s", file.NewName, err)
				continue
			}
			// SDKv2 resources and data sources alike are schema-bearing and
			// checked; the legacy stem locates a moved file's flat-layout
			// predecessor.
			for _, r := range resolved {
				legacyStem := "data_source_"
				if r.IsResource() {
					legacyStem = "resource_"
				}
				log.Infof("==> Checking %s %s breaking change...", r.Kind, r.TypeName)
				if !checkBreakingChange(r.ImplPath, r.TypeName, legacyStem, *diffBase, *diffHead) {
					exitCode = 1
				}
			}
			// Framework-native registrations — managed resources, data
			// sources, ephemerals, list resources and actions — are checked
			// the same way through the framework AST parser.
			fwResolved, err := splitlayout.FrameworkResolve(product, stem)
			if err != nil {
				log.Warnf("fail to resolve framework registrations of %s. Error: %s", file.NewName, err)
				continue
			}
			for _, r := range fwResolved {
				legacyStem := ""
				switch r.Kind {
				case splitlayout.KindResource:
					legacyStem = "resource_"
				case splitlayout.KindDataSource:
					legacyStem = "data_source_"
				}
				log.Infof("==> Checking %s %s breaking change...", r.Kind, r.TypeName)
				if !checkBreakingChange(r.ImplPath, r.TypeName, legacyStem, *diffBase, *diffHead) {
					exitCode = 1
				}
			}
			if len(resolved) == 0 && len(fwResolved) == 0 {
				log.Warnf("==> %s registers no resource, data source, ephemeral, action or list resource", file.NewName)
			}
		}
	}

	os.Exit(exitCode)
}

// CI must supply the same range used to select files. Standalone local use
// retains the historical last-commit default; partial/invalid ranges fail closed.
func resolveRevisions(base, head string) (string, string, error) {
	if base == "" && head == "" && os.Getenv("GITHUB_ACTIONS") != "true" {
		base, head = "HEAD^", "HEAD"
	}
	if base == "" || head == "" {
		return "", "", fmt.Errorf("both DIFF_BASE and DIFF_HEAD (or -base and -head) are required")
	}
	resolve := func(rev string) (string, error) {
		out, err := exec.Command("git", "rev-parse", "--verify", "--end-of-options", rev+"^{commit}").Output()
		if err != nil {
			return "", fmt.Errorf("invalid comparison revision %q: %w", rev, err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	b, err := resolve(base)
	if err != nil {
		return "", "", err
	}
	h, err := resolve(head)
	return b, h, err
}

// checkSingleResource checks a single registered entity by its full type
// name (e.g., "alicloud_ecs_instance", "alicloud_ecs_images" or
// "alicloud_kms_plaintext"), whatever its kind: resource, data source,
// ephemeral, action or list resource.
func checkSingleResource(fullName string) bool {
	// Remove alicloud_ prefix if present
	resName := strings.TrimPrefix(fullName, "alicloud_")
	typeName := "alicloud_" + resName

	// Flat layout first: a type name can exist as a resource, a data source
	// or both, and both are checked.
	passed, checked := true, false
	for _, legacyStem := range []string{"resource_", "data_source_"} {
		filePath := "alicloud/" + legacyStem + typeName + ".go"
		if _, err := os.Stat(filePath); err != nil {
			continue
		}
		checked = true
		kind := "resource"
		if legacyStem == "data_source_" {
			kind = "data source"
		}
		log.Infof("==> Checking %s %s breaking change...", kind, typeName)
		passed = checkBreakingChange(filePath, typeName, legacyStem, *diffBase, *diffHead) && passed
	}
	if checked {
		return passed
	}

	// Migrated entities live under alicloud/service/<product>/; fall back to
	// the registrations when the flat-layout files are gone.
	if r := splitlayout.FindByTypeName(typeName); r != nil {
		legacyStem := "data_source_"
		if r.IsResource() {
			legacyStem = "resource_"
		}
		log.Infof("==> Checking %s %s breaking change...", r.Kind, typeName)
		return checkBreakingChange(r.ImplPath, typeName, legacyStem, *diffBase, *diffHead)
	}
	// Framework-native entities are checked through the same AST parsers.
	if r := splitlayout.FrameworkFindByTypeName(typeName); r != nil {
		legacyStem := ""
		switch r.Kind {
		case splitlayout.KindResource:
			legacyStem = "resource_"
		case splitlayout.KindDataSource:
			legacyStem = "data_source_"
		}
		log.Infof("==> Checking %s %s breaking change...", r.Kind, typeName)
		return checkBreakingChange(r.ImplPath, typeName, legacyStem, *diffBase, *diffHead)
	}
	log.Errorf("No implementation file found for %s in the flat or split layouts", typeName)
	return false
}

// checkBreakingChange checks breaking changes for one implementation file
// between two git revisions. fullTypeName (e.g. "alicloud_cloudauth_face_config")
// together with legacyStem ("resource_" or "data_source_") locates the
// pre-split flat-layout file: a split-layout file that is new at oldRevision
// is usually a moved entity, not a new one, and must be compared against its
// legacy path. An empty legacyStem means the kind has no flat-layout history
// (ephemerals, actions and list resources were born in the split layout).
func checkBreakingChange(filePath, fullTypeName, legacyStem, oldRevision, newRevision string) bool {
	newContent, err := getFileContentFromGit(filePath, newRevision)
	if err != nil {
		log.Warningf("Cannot get new version of %s: %v", filePath, err)
		return false
	}
	newResolver := gitPackageResolver(filePath, newRevision)

	oldPath := filePath
	oldContent, err := getFileContentFromGit(oldPath, oldRevision)
	if err != nil && isFileNew(oldPath, oldRevision) {
		legacyPath := "alicloud/" + legacyStem + fullTypeName + ".go"
		if fullTypeName == "" || legacyStem == "" || isFileNew(legacyPath, oldRevision) {
			log.Infof("This is a new file, checking for new entity requirements...")
			return checkNewEntityRequiredFields(newContent, newResolver)
		}
		// A migrated resource's old helpers also live in the flat layout.
		oldPath = legacyPath
		oldContent, err = getFileContentFromGit(oldPath, oldRevision)
	}
	if err != nil {
		log.Warningf("Cannot get old version of %s: %v", oldPath, err)
		return false
	}

	return compareBreakingChangeWithResolvers(fullTypeName, oldContent, newContent, gitPackageResolver(oldPath, oldRevision), newResolver)
}

// compareBreakingChange compares two resource file versions for schema and
// retry-code breaking changes.
func compareBreakingChange(resourceName, oldContent, newContent string) bool {
	return compareBreakingChangeWithResolvers(resourceName, oldContent, newContent, nil, nil)
}

func compareBreakingChangeWithResolvers(resourceName, oldContent, newContent string, oldResolver, newResolver sdkPackageResolver) bool {
	// Parse schemas using AST; the SDKv2 and framework shapes are disjoint,
	// so parsing both covers migrated files on either side of the split.
	oldAttrs := parseSchemasWithResolver(oldContent, oldResolver)
	newAttrs := parseSchemasWithResolver(newContent, newResolver)
	ctx := analyzeForceNewContext(resourceName, oldContent)
	schemaBreaking := isBreakingChangeWithContext(oldAttrs, newAttrs, ctx)

	// Check retry error codes changes - parse from full file content
	oldRetryCodes := ParseRetryErrorCodesFromContent(oldContent)
	newRetryCodes := ParseRetryErrorCodesFromContent(newContent)
	mergeBuiltinRetryPolicyCodes(newRetryCodes, newContent)
	retryBreaking := IsRetryCodeBreaking(oldRetryCodes, newRetryCodes)

	if !schemaBreaking && !retryBreaking {
		log.Infof("--- PASS")
		return true
	} else {
		log.Errorf("--- FAIL")
		return false
	}
}

// nestedFieldUnresolved reports whether a missing attribute is a field of an
// object that the new revision no longer resolves, rather than a field that was
// removed. Only a field read from an attr.Type list can be in that state: the
// object's field list is a package-level variable, and a reference to a variable
// declared in a sibling file cannot be followed by a single-file parse. Any
// other field under the same parent proves that the object is still parsed, in
// which case the removal is real.
func nestedFieldUnresolved(fieldName string, oldAttr map[string]interface{}, newAttrs map[string]map[string]interface{}) bool {
	if oldAttr["FromTypeList"] != true {
		return false
	}
	dot := strings.LastIndex(fieldName, ".")
	if dot < 0 {
		return false
	}
	parent := fieldName[:dot] + "."
	for name := range newAttrs {
		if strings.HasPrefix(name, parent) {
			return false
		}
	}
	return true
}

// forceNewCorrectionRegistry holds maintainer-approved (resourceType, attrPath)
// exemptions for Non-ForceNew -> ForceNew transitions that static Update
// analysis cannot automatically prove safe (for example, when old Update sent
// the attribute to an API that always rejected updates, or delegated through an
// external helper). Because CI pins scripts/compatibility from master via
// PinChecker, entries require maintainer review on master and fail closed when
// absent. Remove entries once the change has been merged and released.
var forceNewCorrectionRegistry = map[string]map[string]string{
	// alicloud_oos_state_configuration.schedule_type: the OOS
	// Create/UpdateStateConfiguration API accepts a single ScheduleType value
	// ("rate"), so a legal configuration can never change this attribute and
	// ForceNew never triggers replacement; the flag only documents that reality
	// and satisfies the coverage gate (provider change: MR 31697247).
	"alicloud_oos_state_configuration": {
		"schedule_type": "singleton value space (\"rate\" is the only legal ScheduleType), so the attribute can never change; ForceNew has no behavioral effect",
	},
}

type forceNewCheckContext struct {
	resourceName    string
	noUpdateHandler bool
	updateAnalyzed  bool
	updateAccessed  map[string]struct{}
}

func isBoolTrue(v interface{}) bool {
	b, ok := v.(bool)
	return ok && b
}

func forceNewAdditionAllowed(fieldName string, oldAttr map[string]interface{}, oldAttrs map[string]map[string]interface{}, ctx *forceNewCheckContext) (string, bool) {
	// Computed-only attributes cannot be configured by users, so ForceNew has no
	// behavioral effect.
	if !isBoolTrue(oldAttr["Optional"]) && !isBoolTrue(oldAttr["Required"]) && isBoolTrue(oldAttr["Computed"]) {
		return "computed-only attribute", true
	}

	// If any ancestor block was already ForceNew in the old schema, marking a
	// nested child ForceNew does not introduce new replacement behavior.
	parts := strings.Split(fieldName, ".")
	for i := 1; i < len(parts); i++ {
		ancestor := strings.Join(parts[:i], ".")
		if parentAttr, ok := oldAttrs[ancestor]; ok && isBoolTrue(parentAttr["ForceNew"]) {
			return fmt.Sprintf("ancestor %q was already ForceNew", ancestor), true
		}
	}

	if ctx == nil {
		return "", false
	}

	if ctx.resourceName != "" {
		if attrs, ok := forceNewCorrectionRegistry[ctx.resourceName]; ok {
			if reason, ok := attrs[fieldName]; ok {
				return fmt.Sprintf("registered ForceNew correction: %s", reason), true
			}
		}
	}

	if ctx.noUpdateHandler {
		return "previous resource had no Update handler", true
	}

	if ctx.updateAnalyzed && !isAttrAccessedInUpdate(fieldName, ctx.updateAccessed) {
		return "attribute was not handled in previous Update", true
	}

	return "", false
}

func isAttrAccessedInUpdate(fieldPath string, accessed map[string]struct{}) bool {
	for key := range accessed {
		if key == fieldPath || strings.HasPrefix(fieldPath, key+".") || strings.HasPrefix(key, fieldPath+".") {
			return true
		}
	}
	return false
}

// normalizeAttrPath drops SDKv2 numeric indices and collection count suffixes
// (e.g. "dlq_policy.0.enabled" -> "dlq_policy.enabled", "tags.%" -> "tags") so
// runtime state keys align with schema attribute paths.
func normalizeAttrPath(raw string) string {
	if raw == "" {
		return ""
	}
	segments := strings.Split(raw, ".")
	out := make([]string, 0, len(segments))
	for _, seg := range segments {
		if seg == "" || seg == "#" || seg == "%" {
			continue
		}
		if n, err := strconv.Atoi(seg); err == nil && n >= 0 {
			continue
		}
		out = append(out, seg)
	}
	return strings.Join(out, ".")
}

func analyzeForceNewContext(resourceName, oldContent string) *forceNewCheckContext {
	ctx := &forceNewCheckContext{resourceName: resourceName}
	if strings.TrimSpace(oldContent) == "" {
		return ctx
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", oldContent, 0)
	if err != nil {
		return ctx
	}

	localFuncs := make(map[string]*ast.FuncDecl)
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name != nil && fn.Body != nil {
			localFuncs[fn.Name.Name] = fn
		}
	}

	var managedResources []*ast.CompositeLit
	ast.Inspect(file, func(n ast.Node) bool {
		compLit, ok := n.(*ast.CompositeLit)
		if !ok || !isSDKResourceLit(compLit) {
			return true
		}
		if hasManagedResourceHooks(compLit) {
			managedResources = append(managedResources, compLit)
		}
		return true
	})

	// Fail closed when zero or multiple top-level managed SDKv2 resources are
	// present (e.g. framework-native resources or multi-resource files).
	if len(managedResources) != 1 {
		return ctx
	}

	resLit := managedResources[0]
	updateExpr, hasUpdateField := findCompositeField(resLit, "Update", "UpdateContext", "UpdateWithoutTimeout")
	if !hasUpdateField || isNoopOrNilUpdateExpr(updateExpr) {
		ctx.noUpdateHandler = true
		return ctx
	}

	readFnName := ""
	if readExpr, ok := findCompositeField(resLit, "Read", "ReadContext", "ReadWithoutTimeout"); ok {
		if ident, ok := readExpr.(*ast.Ident); ok {
			readFnName = ident.Name
		}
	}

	var (
		updateType *ast.FuncType
		updateBody *ast.BlockStmt
	)
	switch expr := updateExpr.(type) {
	case *ast.Ident:
		fn, ok := localFuncs[expr.Name]
		if !ok || fn.Body == nil {
			return ctx
		}
		updateType = fn.Type
		updateBody = fn.Body
	case *ast.FuncLit:
		updateType = expr.Type
		updateBody = expr.Body
	default:
		return ctx
	}

	dName, foundParam := findResourceDataParam(updateType)
	if !foundParam {
		return ctx
	}

	accessed := make(map[string]struct{})
	if dName == "" || dName == "_" {
		// ResourceData parameter is explicitly ignored, so Update cannot read
		// any schema attribute.
		ctx.updateAnalyzed = true
		ctx.updateAccessed = accessed
		return ctx
	}

	visited := make(map[string]bool)
	if !collectUpdateAccessedAttrs(updateBody, dName, localFuncs, readFnName, accessed, visited) {
		return ctx
	}

	ctx.updateAnalyzed = true
	ctx.updateAccessed = accessed
	return ctx
}

func isSDKResourceLit(compLit *ast.CompositeLit) bool {
	return isSDKType(compLit.Type, "Resource")
}

func isSDKType(expr ast.Expr, name string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == "schema" && sel.Sel.Name == name
}

func hasManagedResourceHooks(compLit *ast.CompositeLit) bool {
	_, ok := findCompositeField(
		compLit,
		"Create", "CreateContext", "CreateWithoutTimeout",
		"Update", "UpdateContext", "UpdateWithoutTimeout",
		"Delete", "DeleteContext", "DeleteWithoutTimeout",
	)
	return ok
}

func findCompositeField(compLit *ast.CompositeLit, names ...string) (ast.Expr, bool) {
	for _, elt := range compLit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		for _, name := range names {
			if key.Name == name {
				return kv.Value, true
			}
		}
	}
	return nil, false
}

func isNoopOrNilUpdateExpr(expr ast.Expr) bool {
	switch v := expr.(type) {
	case *ast.Ident:
		return v.Name == "nil"
	case *ast.SelectorExpr:
		if x, ok := v.X.(*ast.Ident); ok && x.Name == "schema" {
			return v.Sel.Name == "Noop" || v.Sel.Name == "NoopContext"
		}
	}
	return false
}

func findResourceDataParam(fnType *ast.FuncType) (string, bool) {
	if fnType == nil || fnType.Params == nil {
		return "", false
	}
	for _, field := range fnType.Params.List {
		if !isResourceDataType(field.Type) {
			continue
		}
		if len(field.Names) == 0 {
			return "", true
		}
		return field.Names[0].Name, true
	}
	return "", false
}

func isResourceDataType(expr ast.Expr) bool {
	star, ok := expr.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && x.Name == "schema" && sel.Sel.Name == "ResourceData"
}

func paramNameAt(fnType *ast.FuncType, index int) (string, bool) {
	if fnType == nil || fnType.Params == nil || index < 0 {
		return "", false
	}
	pos := 0
	for _, field := range fnType.Params.List {
		if _, isVariadic := field.Type.(*ast.Ellipsis); isVariadic {
			return "", false
		}
		if len(field.Names) == 0 {
			if pos == index {
				return "", true
			}
			pos++
			continue
		}
		for _, name := range field.Names {
			if pos == index {
				return name.Name, true
			}
			pos++
		}
	}
	return "", false
}

func collectUpdateAccessedAttrs(
	body *ast.BlockStmt,
	dName string,
	localFuncs map[string]*ast.FuncDecl,
	readFnName string,
	accessed map[string]struct{},
	visited map[string]bool,
) bool {
	if body == nil {
		return false
	}
	opaque := false

	ast.PreorderStack(body, nil, func(n ast.Node, stack []ast.Node) bool {
		if opaque {
			return false
		}
		// Fail closed if an inner closure or declaration shadows/reassigns dName.
		switch stmt := n.(type) {
		case *ast.FuncLit:
			if stmt.Type != nil && stmt.Type.Params != nil {
				for _, field := range stmt.Type.Params.List {
					for _, name := range field.Names {
						if name.Name == dName {
							opaque = true
							return false
						}
					}
				}
			}
		case *ast.ValueSpec:
			for _, name := range stmt.Names {
				if name.Name == dName {
					opaque = true
					return false
				}
			}
		case *ast.AssignStmt:
			for _, lhs := range stmt.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Name == dName {
					opaque = true
					return false
				}
			}
		case *ast.RangeStmt:
			if id, ok := stmt.Key.(*ast.Ident); ok && id.Name == dName {
				opaque = true
				return false
			}
			if id, ok := stmt.Value.(*ast.Ident); ok && id.Name == dName {
				opaque = true
				return false
			}
		}

		ident, ok := n.(*ast.Ident)
		if !ok || ident.Name != dName {
			return true
		}

		if len(stack) == 0 {
			opaque = true
			return false
		}
		parent := stack[len(stack)-1]

		switch p := parent.(type) {
		case *ast.SelectorExpr:
			if p.Sel == ident {
				// Struct field or method name happens to match dName.
				return true
			}
			if p.X != ident || len(stack) < 2 {
				opaque = true
				return false
			}
			call, ok := stack[len(stack)-2].(*ast.CallExpr)
			if !ok || call.Fun != p {
				opaque = true
				return false
			}
			switch p.Sel.Name {
			case "Id", "IsNewResource", "Timeout", "Partial", "SetPartial",
				"SetId", "MarkNewResource", "Set", "ConnInfo", "SetConnInfo",
				"SetType", "NewForceNew":
				return true
			case "HasChange", "HasChanges", "Get", "GetOk", "GetOkExists", "GetChange":
				if len(call.Args) == 0 {
					opaque = true
					return false
				}
				for _, arg := range call.Args {
					lit, ok := arg.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						opaque = true
						return false
					}
					key, err := strconv.Unquote(lit.Value)
					if err != nil {
						opaque = true
						return false
					}
					if normalized := normalizeAttrPath(key); normalized != "" {
						accessed[normalized] = struct{}{}
					} else {
						opaque = true
						return false
					}
				}
				return true
			default:
				// Any other method on ResourceData (e.g. HasChangeExcept,
				// GetRawConfig, GetRawPlan, State) fails closed.
				opaque = true
				return false
			}

		case *ast.KeyValueExpr:
			if p.Key == ident {
				return true
			}
			opaque = true
			return false

		case *ast.Field:
			return true

		case *ast.CallExpr:
			argIdx := -1
			for i, arg := range p.Args {
				if arg == ident {
					argIdx = i
					break
				}
			}
			if argIdx < 0 {
				opaque = true
				return false
			}
			switch callee := p.Fun.(type) {
			case *ast.Ident:
				if readFnName != "" && callee.Name == readFnName {
					return true
				}
				if callee.Name == "setTags" {
					accessed["tags"] = struct{}{}
					return true
				}
				target, ok := localFuncs[callee.Name]
				if !ok || target.Body == nil {
					opaque = true
					return false
				}
				paramName, ok := paramNameAt(target.Type, argIdx)
				if !ok {
					opaque = true
					return false
				}
				if paramName == "" || paramName == "_" {
					return true
				}
				visitKey := callee.Name + ":" + paramName
				if visited[visitKey] {
					return true
				}
				visited[visitKey] = true
				if !collectUpdateAccessedAttrs(target.Body, paramName, localFuncs, readFnName, accessed, visited) {
					opaque = true
					return false
				}
				return true
			case *ast.SelectorExpr:
				// Standard repo tag helpers exclusively update the "tags" attribute.
				if callee.Sel.Name == "SetResourceTags" || callee.Sel.Name == "SetTags" {
					accessed["tags"] = struct{}{}
					return true
				}
				opaque = true
				return false
			default:
				opaque = true
				return false
			}

		default:
			opaque = true
			return false
		}
	})

	return !opaque
}

func IsBreakingChange(oldAttrs, newAttrs map[string]map[string]interface{}) (res bool) {
	return isBreakingChangeWithContext(oldAttrs, newAttrs, nil)
}

// Existing configurations can omit a newly added optional block entirely.
// Framework blocks have a type but no Optional flag. An unresolved SDK helper
// has neither, so its children still require review.
func newRequiredFieldAllowed(fieldName string, oldAttrs, newAttrs map[string]map[string]interface{}) (string, bool) {
	parts := strings.Split(fieldName, ".")
	for i := 1; i < len(parts); i++ {
		ancestor := strings.Join(parts[:i], ".")
		if _, existed := oldAttrs[ancestor]; existed {
			continue
		}
		ancestorAttr, existsNow := newAttrs[ancestor]
		if !existsNow || isBoolTrue(ancestorAttr["Required"]) {
			continue
		}
		if isBoolTrue(ancestorAttr["Optional"]) || (ancestorAttr["Type"] != nil && !isBoolTrue(ancestorAttr["Computed"])) {
			return fmt.Sprintf("under newly added optional ancestor %q", ancestor), true
		}
	}
	return "", false
}

func isBreakingChangeWithContext(oldAttrs, newAttrs map[string]map[string]interface{}, ctx *forceNewCheckContext) (res bool) {
	// First check for removed attributes
	for filedName, oldAttr := range oldAttrs {
		// Check if attribute was deleted
		newAttr, attributeExists := newAttrs[filedName]
		if !attributeExists {
			// A field read from an attr.Type list is visible only while the
			// object that lists it is statically resolvable, and that list is
			// commonly a package-level variable. Moving the variable to a
			// sibling file — which this single-file comparison does not read —
			// therefore looks exactly like deleting every field it lists. The
			// parent object still resolving in the new revision (one of its
			// fields is present) is what separates a real removal from that
			// blind spot; without it the removal cannot be confirmed.
			if nestedFieldUnresolved(filedName, oldAttr, newAttrs) {
				log.Warningf("[Warning]: cannot confirm '%v' was removed: the object that declares it is not resolvable in the new revision", filedName)
				continue
			}
			res = true
			log.Errorf("[Breaking Change]: Attribute '%v' should not been removed!", filedName)
			continue
		}

		// Optional -> Required
		oldOptional, oldHasOptional := oldAttr["Optional"]
		_, oldHasRequired := oldAttr["Required"]
		newRequired, newHasRequired := newAttr["Required"]

		// Check if field changed from optional to required
		isOldOptional := (oldHasOptional && oldOptional.(bool)) || (!oldHasOptional && !oldHasRequired)
		isNewRequired := newHasRequired && newRequired.(bool)

		if isOldOptional && isNewRequired {
			res = true
			log.Errorf("[Breaking Change]: '%v' should not been changed from optional to required!", filedName)
		}

		// Check if field changed from non-required to required (when neither was explicitly optional)
		if !oldHasRequired && newHasRequired && newRequired.(bool) {
			// Only if it wasn't explicitly optional before
			if !oldHasOptional || !oldOptional.(bool) {
				res = true
				log.Errorf("[Breaking Change]: '%v' should not been changed to required!", filedName)
			}
		}

		// Type changed
		typPrev, exist1 := oldAttr["Type"]
		typCurr, exist2 := newAttr["Type"]

		if exist1 && exist2 && typPrev != typCurr {
			res = true
			log.Errorf("[Breaking Change]: '%v' type should not been changed from %v to %v!", filedName, typPrev, typCurr)
		}

		// Non-ForceNew -> ForceNew
		oldForceNew := isBoolTrue(oldAttr["ForceNew"])
		newForceNew := isBoolTrue(newAttr["ForceNew"])
		if !oldForceNew && newForceNew {
			if reason, ok := forceNewAdditionAllowed(filedName, oldAttr, oldAttrs, ctx); ok {
				log.Infof("[Info]: '%v' changed to ForceNew is allowed (%s)", filedName, reason)
			} else {
				res = true
				log.Errorf("[Breaking Change]: '%v' should not been changed to ForceNew!", filedName)
			}
		}

		// Type string/int: valid values
		validateValuesOld, exist1 := oldAttr["ValidateFuncValues"]
		validateValuesNew, exist2 := newAttr["ValidateFuncValues"]
		if exist1 {
			if !exist2 {
				log.Warningf("[Warning]: '%v' ValidateFunc should not been removed!", filedName)
			} else {
				for key, _ := range validateValuesOld.(map[string]struct{}) {
					if _, ok := validateValuesNew.(map[string]struct{})[key]; !ok {
						res = true
						log.Errorf("[Breaking Change]: '%v' valid value %s should not been removed!", filedName, key)
					}
				}
			}
		}
	}

	// Check for newly added required attributes.
	for fieldName, newAttr := range newAttrs {
		if _, existedBefore := oldAttrs[fieldName]; existedBefore || !isBoolTrue(newAttr["Required"]) {
			continue
		}
		if reason, ok := newRequiredFieldAllowed(fieldName, oldAttrs, newAttrs); ok {
			log.Infof("[Info]: New required attribute '%v' is allowed (%s)", fieldName, reason)
			continue
		}
		res = true
		log.Errorf("[Breaking Change]: New required attribute '%v' should not been added! New fields must be Optional.", fieldName)
	}

	return
}

// getFileContentFromGit retrieves file content from git at specified revision
func getFileContentFromGit(filePath, revision string) (string, error) {
	cmd := exec.Command("git", "show", fmt.Sprintf("%s:%s", revision, filePath))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// sdkPackageResolver returns previously unseen sibling sources matching ident.
type sdkPackageResolver func(ident string) []string

var sdkIdentPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Search only when a schema references an unknown name. The flat alicloud
// package has thousands of files and CI may have a blobless checkout.
func gitPackageResolver(filePath, revision string) sdkPackageResolver {
	dir := path.Dir(filePath)
	loadedFiles := map[string]bool{filePath: true}
	searched := map[string]bool{}
	return func(ident string) []string {
		if searched[ident] || !sdkIdentPattern.MatchString(ident) {
			return nil
		}
		searched[ident] = true
		out, err := exec.Command("git", "grep", "-l", "-w", "-e", ident, revision, "--",
			fmt.Sprintf(":(glob)%s/*.go", dir),
			fmt.Sprintf(":!(glob)%s/*_test.go", dir)).Output()
		if err != nil {
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
				log.Warningf("Cannot search for %s in %s:%s: %v", ident, revision, dir, err)
			}
			return nil
		}
		var sources []string
		for _, line := range strings.Split(string(out), "\n") {
			rev, siblingPath, ok := strings.Cut(strings.TrimSpace(line), ":")
			if !ok || rev != revision || loadedFiles[siblingPath] || strings.HasSuffix(siblingPath, "_test.go") {
				continue
			}
			loadedFiles[siblingPath] = true
			source, err := getFileContentFromGit(siblingPath, revision)
			if err != nil {
				log.Warningf("Cannot read %s:%s: %v", revision, siblingPath, err)
				continue
			}
			sources = append(sources, source)
		}
		return sources
	}
}

// isFileNew checks if a file is new (doesn't exist in the specified revision)
func isFileNew(filePath, revision string) bool {
	cmd := exec.Command("git", "cat-file", "-e", fmt.Sprintf("%s:%s", revision, filePath))
	err := cmd.Run()
	return err != nil // If error, file doesn't exist in that revision
}

// checkNewEntityRequiredFields checks if a new resource, data source,
// ephemeral or action has required fields
// For new entities, having required fields is acceptable, we just log them
func checkNewEntityRequiredFields(content string, resolver sdkPackageResolver) bool {
	attrs := parseSchemasWithResolver(content, resolver)
	hasRequiredFields := false

	for fieldName, attr := range attrs {
		if required, ok := attr["Required"]; ok && required.(bool) {
			hasRequiredFields = true
			log.Infof("  New entity has required field: '%s'", fieldName)
		}
	}

	if hasRequiredFields {
		log.Infof("Note: New entities can have required fields. This is acceptable for new entities.")
	}
	log.Infof("--- PASS (new entity)")
	return true
}

// ParseSchemaFromAST uses Go AST to parse schema definition from source code
func ParseSchemaFromAST(source string) map[string]map[string]interface{} {
	return parseSDKSchemaWithResolver(source, nil)
}

const maxSDKSchemaDepth = 8

type sdkSchemaExtractor struct {
	attrs    map[string]map[string]interface{}
	funcs    map[string]*ast.FuncDecl
	decls    map[string]ast.Expr
	resolver sdkPackageResolver
}

func parseSDKSchemaWithResolver(source string, resolver sdkPackageResolver) map[string]map[string]interface{} {
	e := &sdkSchemaExtractor{
		attrs:    make(map[string]map[string]interface{}),
		funcs:    make(map[string]*ast.FuncDecl),
		decls:    make(map[string]ast.Expr),
		resolver: resolver,
	}
	mainFile := e.indexSource(source)
	if mainFile != nil {
		for _, root := range sdkSchemaRoots(mainFile) {
			e.extractSchemaMapExpr(root.expr, "", root.locals, 0)
		}
	}
	return e.attrs
}

func isSDKSchemaPointer(expr ast.Expr) bool {
	star, ok := expr.(*ast.StarExpr)
	return ok && isSDKType(star.X, "Schema")
}

func isSchemaMap(lit *ast.CompositeLit) bool {
	m, ok := lit.Type.(*ast.MapType)
	return ok && isSDKSchemaPointer(m.Value)
}

type sdkSchemaRoot struct {
	expr   ast.Expr
	locals map[string]ast.Expr
}

// Only the main file supplies roots. Prefer registered resources and data
// sources, then hookless resources, then standalone maps used by fixtures.
func sdkSchemaRoots(file *ast.File) []sdkSchemaRoot {
	var hooked, resources, standalone []sdkSchemaRoot
	ast.PreorderStack(file, nil, func(n ast.Node, stack []ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		resource := isSDKResourceLit(lit)
		root := sdkSchemaRoot{expr: lit}
		hasHooks := false
		if resource {
			root.expr, _ = findCompositeField(lit, "Schema")
			_, read := findCompositeField(lit, "Read", "ReadContext", "ReadWithoutTimeout")
			hasHooks = read || hasManagedResourceHooks(lit)
		} else if !isSchemaMap(lit) {
			return true
		}
		if !hasHooks && len(hooked) > 0 {
			return true
		}
		for _, parent := range stack {
			switch p := parent.(type) {
			case *ast.CompositeLit:
				if !hasHooks && (isSchemaMap(p) || (resource && isSDKType(p.Type, "Schema"))) {
					return true
				}
			case *ast.FuncDecl:
				if !hasHooks && returnsSDKSchema(p.Type) {
					return true
				}
			case *ast.FuncLit:
				if !hasHooks && returnsSDKSchema(p.Type) {
					return true
				}
			case *ast.BlockStmt:
				root.locals = withLocalDecls(p, root.locals)
			}
		}
		switch {
		case hasHooks:
			hooked = append(hooked, root)
		case resource:
			resources = append(resources, root)
		default:
			standalone = append(standalone, root)
		}
		return true
	})
	if len(hooked) > 0 {
		return hooked
	}
	if len(resources) > 0 {
		return resources
	}
	return standalone
}

func returnsSDKSchema(fn *ast.FuncType) bool {
	return fn.Results != nil && len(fn.Results.List) == 1 && isSDKSchemaPointer(fn.Results.List[0].Type)
}

func (e *sdkSchemaExtractor) known(name string) bool {
	_, declared := e.decls[name]
	return declared || e.funcs[name] != nil
}

// Index declarations without letting sibling files replace earlier bindings.
func (e *sdkSchemaExtractor) indexSource(source string) *ast.File {
	file, err := parser.ParseFile(token.NewFileSet(), "", source, parser.SkipObjectResolution)
	if err != nil {
		log.Warningf("Failed to parse file: %v", err)
		return nil
	}
	values := make(map[string]ast.Expr)
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && !e.known(d.Name.Name) {
				e.funcs[d.Name.Name] = d
			}
		case *ast.GenDecl:
			addSDKValues(d, values)
		}
	}
	for name, value := range values {
		if !e.known(name) {
			e.decls[name] = value
		}
	}
	return file
}

func addSDKValues(decl *ast.GenDecl, dst map[string]ast.Expr) {
	if decl.Tok != token.VAR && decl.Tok != token.CONST {
		return
	}
	for _, spec := range decl.Specs {
		v := spec.(*ast.ValueSpec)
		for i, name := range v.Names {
			var value ast.Expr
			if len(v.Values) == len(v.Names) {
				value = v.Values[i]
			}
			dst[name.Name] = value
		}
	}
}

func withLocalDecls(body *ast.BlockStmt, parent map[string]ast.Expr) map[string]ast.Expr {
	locals := make(map[string]ast.Expr)
	maps.Copy(locals, parent)
	for _, stmt := range body.List {
		switch s := stmt.(type) {
		case *ast.DeclStmt:
			if decl, ok := s.Decl.(*ast.GenDecl); ok {
				addSDKValues(decl, locals)
			}
		case *ast.AssignStmt:
			if (s.Tok != token.DEFINE && s.Tok != token.ASSIGN) || len(s.Lhs) != len(s.Rhs) {
				continue
			}
			for i, lhs := range s.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					locals[id.Name] = s.Rhs[i]
				}
			}
		}
	}
	return locals
}

// A local closure captures its enclosing declarations. Package declarations
// must be evaluated independently of the caller's locals.
func (e *sdkSchemaExtractor) resolveSchemaIdent(name string, locals map[string]ast.Expr) (ast.Expr, map[string]ast.Expr) {
	if value, ok := locals[name]; ok {
		return value, locals
	}
	// Looking up built-ins such as make or nil would match most of the package.
	if !e.known(name) && e.resolver != nil && !doc.IsPredeclared(name) {
		for _, source := range e.resolver(name) {
			e.indexSource(source)
		}
	}
	if fn := e.funcs[name]; fn != nil {
		return &ast.FuncLit{Type: fn.Type, Body: fn.Body}, nil
	}
	return e.decls[name], nil
}

// Maps, fields and Elem resources all follow the same references. Bound both
// helper recursion and nested blocks, and visit only the callee's own returns.
func (e *sdkSchemaExtractor) walkSchemaExpr(expr ast.Expr, locals map[string]ast.Expr, depth int, visit func(*ast.CompositeLit, map[string]ast.Expr, int)) {
	if depth > maxSDKSchemaDepth {
		return
	}
	switch node := ast.Unparen(expr).(type) {
	case *ast.CompositeLit:
		visit(node, locals, depth)
	case *ast.UnaryExpr:
		if node.Op == token.AND {
			e.walkSchemaExpr(node.X, locals, depth, visit)
		}
	case *ast.Ident:
		value, scope := e.resolveSchemaIdent(node.Name, locals)
		e.walkSchemaExpr(value, scope, depth+1, visit)
	case *ast.CallExpr:
		id, ok := ast.Unparen(node.Fun).(*ast.Ident)
		if !ok {
			return
		}
		value, scope := e.resolveSchemaIdent(id.Name, locals)
		fn, ok := ast.Unparen(value).(*ast.FuncLit)
		if !ok || fn.Body == nil {
			return
		}
		scope = withLocalDecls(fn.Body, scope)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch stmt := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				if len(stmt.Results) == 1 {
					e.walkSchemaExpr(stmt.Results[0], scope, depth+1, visit)
				}
				return false
			}
			return true
		})
	}
}

func (e *sdkSchemaExtractor) extractSchemaMapExpr(expr ast.Expr, prefix string, locals map[string]ast.Expr, depth int) {
	e.walkSchemaExpr(expr, locals, depth, func(lit *ast.CompositeLit, locals map[string]ast.Expr, depth int) {
		if !isSchemaMap(lit) {
			return
		}
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := kv.Key.(*ast.BasicLit)
			if !ok || key.Kind != token.STRING {
				continue
			}
			name, err := strconv.Unquote(key.Value)
			if err != nil || name == "" {
				continue
			}
			props := map[string]interface{}{"Name": name}
			e.attrs[prefix+name] = props
			e.extractFieldExpr(kv.Value, prefix+name, props, locals, depth)
		}
	})
}

func (e *sdkSchemaExtractor) extractFieldExpr(expr ast.Expr, fieldPath string, props map[string]interface{}, locals map[string]ast.Expr, depth int) {
	e.walkSchemaExpr(expr, locals, depth, func(lit *ast.CompositeLit, locals map[string]ast.Expr, depth int) {
		// The type is implicit for inline map entries such as "enabled": {...}.
		if lit.Type != nil && !isSDKType(lit.Type, "Schema") {
			return
		}
		extractFieldProperties(lit, props)
		if elem, ok := findCompositeField(lit, "Elem"); ok {
			e.extractElemExpr(elem, fieldPath+".", locals, depth+1)
		}
	})
}

func (e *sdkSchemaExtractor) extractElemExpr(expr ast.Expr, prefix string, locals map[string]ast.Expr, depth int) {
	e.walkSchemaExpr(expr, locals, depth, func(lit *ast.CompositeLit, locals map[string]ast.Expr, depth int) {
		if !isSDKResourceLit(lit) {
			return
		}
		if fields, ok := findCompositeField(lit, "Schema"); ok {
			e.extractSchemaMapExpr(fields, prefix, locals, depth)
		}
	})
}

// extractFieldProperties extracts Type, Optional, Required, ForceNew etc from field definition
func extractFieldProperties(compLit *ast.CompositeLit, props map[string]interface{}) {
	for _, elt := range compLit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			var propName string
			if ident, ok := kv.Key.(*ast.Ident); ok {
				propName = ident.Name
			}

			switch propName {
			case "Type":
				// Extract schema.TypeXxx
				if selExpr, ok := kv.Value.(*ast.SelectorExpr); ok {
					if xIdent, ok := selExpr.X.(*ast.Ident); ok && xIdent.Name == "schema" {
						props["Type"] = selExpr.Sel.Name // TypeString, TypeInt, etc.
					}
				}
			case "Optional", "Required", "ForceNew", "Computed":
				// Extract boolean values
				if ident, ok := kv.Value.(*ast.Ident); ok {
					props[propName] = (ident.Name == "true")
				}
			case "ValidateFunc":
				// Extract validation function (simplified for now)
				props[propName] = "present"
			}
		}
	}
}

// parseSchemas extracts schema attributes from SDKv2 and plugin-framework
// shapes alike. The two shapes are disjoint (map[string]*schema.Schema vs
// map[string]schema.Attribute under any import alias), so merging the two
// parsers' output covers every registered entity kind and compares a
// migrated file cleanly against its pre-split flat-layout content.
func parseSchemas(source string) map[string]map[string]interface{} {
	return parseSchemasWithResolver(source, nil)
}

func parseSchemasWithResolver(source string, resolver sdkPackageResolver) map[string]map[string]interface{} {
	attributeMap := parseSDKSchemaWithResolver(source, resolver)
	for name, props := range ParseFrameworkSchemaFromAST(source) {
		attributeMap[name] = props
	}
	return attributeMap
}

// ParseFrameworkSchemaFromAST parses the plugin-framework schema shape. The
// parsing lives in scripts/internal/frameworkschema because the docs
// consistency gate reads the same declaration, and two independent parsers
// would drift: a field the breaking check sees and the docs gate does not is
// exactly the blindness both exist to prevent.
func ParseFrameworkSchemaFromAST(source string) map[string]map[string]interface{} {
	return frameworkschema.Parse(source)
}

// ParseRetryErrorCodesFromContent extracts retry error codes from full file content
// Formats: IsExpectedErrors(err, []string{"Code"}), rdsErrorHasCode(err, "Code") and
// WithExtraCodes("Code") on the shared retry policy (the R5.8 migration shape:
// helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraCodes("Code"), ...)).
// Map structure: map[apiName]map[errorCode]struct{}
func ParseRetryErrorCodesFromContent(content string) map[string]map[string]struct{} {
	retryCodesMap := make(map[string]map[string]struct{})
	// Both helpers may receive a named error such as deleteErr.
	expectedErrorsRegex := regexp.MustCompile(`(?:IsExpectedErrors|rdsErrorHasCode)\(\s*[a-zA-Z_][a-zA-Z0-9_]*,\s*(?:\[\]string\{)?([^})]*)`)
	// WithExtraCodes("Code") keeps the codes on the shared retry policy so the
	// R5.8 migration shape (helper.RetryWithPolicy(..., policy.WithExtraCodes(...), ...))
	// no longer needs an IsExpectedErrors predicate; recognizing it stops the
	// check from reporting the migration itself as deleting retry codes.
	// WithExtraRetryable takes a predicate, not codes, and is not recognized.
	withExtraClosedRegex := regexp.MustCompile(`WithExtraCodes\(([^)]*)\)`)
	// Regex to find action variable: action := "ApiName" or action = "ApiName"
	actionRegex := regexp.MustCompile(`action\s*:?=\s*"([^"]*)"`)

	lines := strings.Split(content, "\n")
	currentAction := ""
	// A WithExtraCodes(...) argument list that does not close on its opening
	// line keeps collecting codes from the following lines, still attributed
	// to the action in scope when the call opened.
	withExtraOpen := false
	withExtraAction := ""

	for _, line := range lines {
		// Look for action definition
		if actionMatches := actionRegex.FindStringSubmatch(line); actionMatches != nil && len(actionMatches) > 1 {
			currentAction = actionMatches[1]
		}

		// Collect WithExtraCodes codes: every closed call on the line (a line
		// may chain several), then the continuation lines of an unterminated
		// one until its closing parenthesis.
		segment := line
		if withExtraOpen {
			// Continuation of a call that opened on an earlier line. The
			// argument list may close mid-line, and whatever follows the ')'
			// can chain further calls (.WithExtraCodes("A",\n).WithExtraCodes("B")),
			// so the remainder falls through to the closed/open detection
			// below instead of being dropped with the closed prefix.
			if idx := strings.Index(segment, ")"); idx >= 0 {
				collectRetryErrorCodes(retryCodesMap, withExtraAction, segment[:idx])
				withExtraOpen = false
				segment = segment[idx+1:]
			} else {
				collectRetryErrorCodes(retryCodesMap, withExtraAction, segment)
				segment = ""
			}
		}
		if !withExtraOpen && segment != "" {
			closedMatches := withExtraClosedRegex.FindAllStringSubmatch(segment, -1)
			for _, match := range closedMatches {
				collectRetryErrorCodes(retryCodesMap, currentAction, match[1])
			}
			if strings.Count(segment, "WithExtraCodes(") > len(closedMatches) {
				// A call opened on this line has not closed yet.
				withExtraOpen = true
				withExtraAction = currentAction
				tail := segment[strings.LastIndex(segment, "WithExtraCodes(")+len("WithExtraCodes("):]
				collectRetryErrorCodes(retryCodesMap, withExtraAction, tail)
			}
		}

		// Look for a supported error-code classifier
		if expectedErrorsMatches := expectedErrorsRegex.FindStringSubmatch(line); expectedErrorsMatches != nil && len(expectedErrorsMatches) > 1 {
			if currentAction == "" {
				// Skip if no action found in current scope
				continue
			}

			errorCodesStr := expectedErrorsMatches[1]

			collectRetryErrorCodes(retryCodesMap, currentAction, errorCodesStr)
		}
	}

	return retryCodesMap
}

// collectRetryErrorCodes records the quoted error codes in codesStr under
// apiName; calls without an attributable API or without codes are skipped.
func collectRetryErrorCodes(retryCodesMap map[string]map[string]struct{}, apiName string, codesStr string) {
	if apiName == "" || codesStr == "" {
		return
	}

	// Extract individual error codes
	codeRegex := regexp.MustCompile(`"([^"]+)"`)
	codeMatches := codeRegex.FindAllStringSubmatch(codesStr, -1)
	if len(codeMatches) == 0 {
		return
	}

	if _, exists := retryCodesMap[apiName]; !exists {
		retryCodesMap[apiName] = make(map[string]struct{})
	}

	for _, match := range codeMatches {
		if len(match) > 1 {
			errorCode := match[1]
			retryCodesMap[apiName][errorCode] = struct{}{}
		}
	}
}

// mergeBuiltinRetryPolicyCodes credits built-in bounded retry error codes
// handled directly by helper.DefaultReadPolicy()/helper.DefaultWritePolicy()
// (SocketTimeout.Exception via transient infra budget and InternalError via
// server 5xx budget) so migrating legacy IsExpectedErrors loops onto
// RetryWithPolicy is not misreported as dropping those codes. Explicit zero
// overrides on the same action scope cancel the corresponding built-in credit.
func mergeBuiltinRetryPolicyCodes(retryCodesMap map[string]map[string]struct{}, content string) {
	actionRegex := regexp.MustCompile(`action\s*:?=\s*"([^"]*)"`)
	builtinPolicyRegex := regexp.MustCompile(`\bDefault(?:Read|Write)Policy\s*\(\s*\)`)
	zero5xxRegex := regexp.MustCompile(`\bMaxServer5xxRetries\s*[:=]\s*0\b`)
	zeroInfraRegex := regexp.MustCompile(`\bMaxTransientInfraRetries\s*[:=]\s*0\b`)

	type scopeState struct {
		hasBuiltin bool
		zero5xx    bool
		zeroInfra  bool
	}
	scopes := make(map[string]*scopeState)
	currentAction := ""
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.SplitN(rawLine, "//", 2)[0]
		if m := actionRegex.FindStringSubmatch(line); len(m) > 1 {
			currentAction = m[1]
		}
		if currentAction == "" {
			continue
		}
		st := scopes[currentAction]
		if builtinPolicyRegex.MatchString(line) {
			if st == nil {
				st = &scopeState{}
				scopes[currentAction] = st
			}
			st.hasBuiltin = true
		}
		if st == nil {
			continue
		}
		if zero5xxRegex.MatchString(line) {
			st.zero5xx = true
		}
		if zeroInfraRegex.MatchString(line) {
			st.zeroInfra = true
		}
	}

	for apiName, st := range scopes {
		if !st.hasBuiltin {
			continue
		}
		if _, exists := retryCodesMap[apiName]; !exists {
			retryCodesMap[apiName] = make(map[string]struct{})
		}
		if !st.zeroInfra {
			retryCodesMap[apiName]["SocketTimeout.Exception"] = struct{}{}
		}
		if !st.zero5xx {
			retryCodesMap[apiName]["InternalError"] = struct{}{}
		}
	}
}

// IsRetryCodeBreaking checks if retry error codes have been reduced for each API
func IsRetryCodeBreaking(oldRetryCodes, newRetryCodes map[string]map[string]struct{}) bool {
	res := false

	// Check each API's retry codes
	for apiName, oldCodes := range oldRetryCodes {
		newCodes, exist := newRetryCodes[apiName]
		if !exist {
			// The entire IsExpectedErrors call was removed for this API
			res = true
			log.Errorf("[Breaking Change]: Retry error codes for API '%s' have been completely removed!", apiName)
			for oldCode := range oldCodes {
				log.Errorf("  - Removed error code: '%s'", oldCode)
			}
			continue
		}

		// Check if any error code was removed
		for oldCode := range oldCodes {
			if _, stillExists := newCodes[oldCode]; !stillExists {
				res = true
				log.Errorf("[Breaking Change]: Retry error code '%s' for API '%s' should not been removed!", oldCode, apiName)
			}
		}
	}

	return res
}
