package consistency

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/frameworkschema"
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/splitlayout"
)

// Options configures one consistency run. All paths resolve against the
// process working directory, which must be the repository root: split-layout
// resolution and entity implementation/docs reads rely on repository-relative
// paths, the same contract as the legacy gate.
type Options struct {
	// Mode selects diff or all-page scope. Empty means diff when a diff input
	// is supplied, all otherwise.
	Mode doccheck.Mode
	// Base and Head select diff mode by running git diff Base Head.
	Base string
	Head string
	// DiffFile selects diff mode from a pre-generated unified diff file.
	DiffFile string
	// Semantic enables the S4 semantic reconciliation (documented defaults,
	// timeouts and value domains) emitted as warnings under SemanticRuleID.
	// It is off by default so the legacy-compatible output is unchanged.
	Semantic bool
}

var (
	fileRegex     = regexp.MustCompile("alicloud/(resource|data_source)[0-9a-zA-Z_]*.go")
	fileTestRegex = regexp.MustCompile("alicloud/(resource|data_source)[0-9a-zA-Z_]*_test.go")
	fileDocsRegex = regexp.MustCompile("website/docs/(r|d|ephemeral-resources|actions|list-resources)/[0-9a-zA-Z_]*.html.markdown")
)

// kindDocsDirs lists the documentation directories that map to an entity kind.
var kindDocsDirs = []string{"r", "d", "ephemeral-resources", "actions", "list-resources"}

// Run executes the consistency check against owner and returns the report.
// Setup errors (bad options, unreadable diff, failed git invocation) return
// an error; per-entity failures are reported as error results and failed
// entities. ModeAll walks every documentation page in the mapped directories
// instead of a diff.
func Run(owner Owner, opts Options) (*Report, error) {
	mode, err := resolveMode(opts)
	if err != nil {
		return nil, err
	}
	var changes []doccheck.FileChange
	switch mode {
	case doccheck.ModeDiff:
		changes, err = doccheck.LoadDiff(doccheck.Options{
			Base:     opts.Base,
			Head:     opts.Head,
			DiffFile: opts.DiffFile,
		})
		if err != nil {
			return nil, err
		}
	case doccheck.ModeAll:
		changes, err = allDocsChanges()
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown mode %q", mode)
	}
	rep := runChangesWith(changes, owner, opts.Semantic)
	rep.Mode = mode
	return rep, nil
}

func resolveMode(opts Options) (doccheck.Mode, error) {
	hasDiff := opts.DiffFile != "" || opts.Base != "" || opts.Head != ""
	mode := opts.Mode
	switch mode {
	case "":
		if hasDiff {
			mode = doccheck.ModeDiff
		} else {
			mode = doccheck.ModeAll
		}
	case doccheck.ModeAll:
		if hasDiff {
			return "", fmt.Errorf("mode all cannot be combined with diff inputs (--diff, --base, --head)")
		}
	case doccheck.ModeDiff:
		if !hasDiff {
			return "", fmt.Errorf("diff mode requires --diff FILE or both --base and --head")
		}
	default:
		return "", fmt.Errorf("unknown mode %q", mode)
	}
	if mode == doccheck.ModeDiff && opts.DiffFile != "" && (opts.Base != "" || opts.Head != "") {
		return "", fmt.Errorf("diff inputs are mutually exclusive: use --diff FILE or --base/--head")
	}
	return mode, nil
}

// allDocsChanges turns every documentation page under the mapped directories
// into a change so all mode reuses the diff-driven pipeline.
func allDocsChanges() ([]doccheck.FileChange, error) {
	var changes []doccheck.FileChange
	for _, dir := range kindDocsDirs {
		pattern := filepath.Join(filepath.FromSlash(doccheck.DefaultDocsRoot), dir, "*.html.markdown")
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return nil, fmt.Errorf("discover docs pages: %w", err)
		}
		sort.Strings(matches)
		for _, match := range matches {
			path := filepath.ToSlash(match)
			if !fileDocsRegex.MatchString(path) {
				continue
			}
			changes = append(changes, doccheck.FileChange{Path: path, Status: doccheck.StatusModified})
		}
	}
	return changes, nil
}

type runner struct {
	owner     Owner
	rep       *Report
	seen      map[string]struct{}
	splitSeen map[string]bool
	semantic  bool
	// sdkv2Impls caches the name-to-implementation index used by the static
	// enum extraction; enumCache caches the parsed values per source file.
	sdkv2Impls      map[string]sdkv2Target
	sdkv2IndexBuilt bool
	enumCache       map[string]map[string][]string
}

// runChanges walks the changed files against the registered entities and
// returns the aggregated report with the legacy-compatible comparison only.
func runChanges(changes []doccheck.FileChange, owner Owner) *Report {
	return runChangesWith(changes, owner, false)
}

// runChangesWith is runChanges with the semantic stage optionally enabled.
func runChangesWith(changes []doccheck.FileChange, owner Owner, semantic bool) *Report {
	r := &runner{
		owner:     owner,
		rep:       &Report{Results: []doccheck.Result{}},
		seen:      make(map[string]struct{}),
		splitSeen: make(map[string]bool),
		semantic:  semantic,
	}
	for _, change := range changes {
		if change.Status == doccheck.StatusDeleted {
			continue
		}
		path := change.Path
		if fileRegex.MatchString(path) {
			if fileTestRegex.MatchString(path) {
				continue
			}
			name := strings.TrimPrefix(strings.TrimSuffix(strings.Split(path, "/")[1], ".go"), "resource_")
			// The flat-layout filename states the kind through its prefix the
			// same way the docs directory does for a page.
			kind := splitlayout.KindResource
			if strings.HasPrefix(name, "data_source_") {
				kind = splitlayout.KindDataSource
			}
			r.checkName(kind, name, path)
			continue
		}
		if fileDocsRegex.MatchString(path) {
			if kind, ok := kindFromDocsDir(path); ok {
				page := strings.Split(path, "/")[3]
				r.checkName(kind, "alicloud_"+strings.TrimSuffix(page, ".html.markdown"), "")
			} else {
				// fileDocsRegex is not anchored, so a page deeper than the
				// repository root still matches it while kindFromDocsDir
				// cannot read a kind off its directory: fail rather than skip.
				r.add(path, 0, doccheck.SeverityError, fmt.Sprintf("docs page %s matches the docs pattern but lives in no directory this checker maps to a kind", path))
				r.fail(path)
			}
			continue
		}
		product, stem, _, ok := splitlayout.IsSplitSource(path)
		if !ok {
			continue
		}
		// The implementation and its test share the stem; the first of the
		// pair to appear in the diff carries both paths.
		if r.splitSeen[product+"/"+stem] {
			continue
		}
		r.splitSeen[product+"/"+stem] = true
		resolved, err := splitlayout.Resolve(product, stem)
		if err != nil {
			r.add(path, 0, doccheck.SeverityWarning, fmt.Sprintf("fail to resolve split-layout file %s. Error: %s", path, err))
			continue
		}
		// One file can register more than one resource, so check every
		// matched registration.
		for _, res := range resolved {
			r.checkName(res.Kind, res.TypeName, res.ImplPath)
		}
		// Framework-native registrations live outside the SDKv2 maps; each
		// registration carries its kind, so a same-named pair splits into
		// two checks.
		fwResolved, err := splitlayout.FrameworkResolve(product, stem)
		if err != nil {
			r.add(path, 0, doccheck.SeverityWarning, fmt.Sprintf("fail to resolve framework registrations of %s. Error: %s", path, err))
			continue
		}
		for _, res := range fwResolved {
			r.checkName(res.Kind, res.TypeName, res.ImplPath)
		}
		if len(resolved) == 0 && len(fwResolved) == 0 {
			r.add(path, 0, doccheck.SeverityWarning, fmt.Sprintf("==> %s registers no resource, data source, ephemeral, action or list resource", path))
		}
	}
	r.checkDeletedPages(changes)
	r.rep.finalize()
	return r.rep
}

func (r *runner) add(path string, line int, severity doccheck.Severity, message string) {
	r.rep.Results = append(r.rep.Results, doccheck.Result{
		Rule:     RuleID,
		Path:     path,
		Line:     line,
		Severity: severity,
		Message:  message,
	})
}

func (r *runner) fail(entity string) {
	for _, existing := range r.rep.Summary.FailedNames {
		if existing == entity {
			return
		}
	}
	r.rep.Summary.FailedNames = append(r.rep.Summary.FailedNames, entity)
}

// finish records the outcome of one comparison. Both schema dialects end
// here so their counts cannot drift apart.
func (r *runner) finish(entity, page string, findings []finding) {
	r.rep.Summary.Compared++
	for _, f := range findings {
		r.add(page, f.Line, doccheck.SeverityError, f.Message)
	}
	if len(findings) == 0 {
		r.rep.Summary.Passed++
		return
	}
	r.fail(entity)
}

// recordDuplicates warns only about input-only fields repeated as outputs.
// Optional+Computed fields are configurable and populated by Read, so both
// their argument and exported-attribute documentation are required.
func (r *runner) recordDuplicates(page string, duplicates []string, schema Schema, docs map[string]DocsAttribute) {
	for _, name := range duplicates {
		if attr, ok := schema[name]; ok && attr.Optional && attr.Computed {
			continue
		}
		line := 0
		if doc, ok := docs[name]; ok {
			line = doc.Line
		}
		r.add(page, line, doccheck.SeverityWarning, fmt.Sprintf("'%s' has been set in the `## Argument Reference` and it should be removed from `## Attributes Reference`", name))
		r.rep.Summary.Duplicates++
	}
}

// checkName deduplicates and runs the consistency pipeline for one resource
// or data source touched by the diff. The dedup key is (kind, name): a
// same-named resource and data source are two entities, each compared once
// with its own schema and docs page, while the implementation and docs page
// of one entity collapse into a single check.
func (r *runner) checkName(kind splitlayout.Kind, resourceName, sourcePath string) {
	frameworkNames := r.owner.FrameworkNames()
	fwKind, dispatched := frameworkDispatch(frameworkNames, kind, resourceName)
	// A type name can be registered by an SDKv2 resource and a framework list
	// resource at once (alicloud_ecs_key_pair), each with its own docs page.
	// The r/ page documents the SDKv2 resource, so the list-resource fallback
	// must not claim it.
	if dispatched && kind == splitlayout.KindResource && r.owner.HasSDKv2Resource(resourceName) {
		dispatched = false
	}
	if dispatched {
		kind = fwKind
		dedupKey := string(kind) + "\x00" + strings.TrimPrefix(resourceName, "data_source_")
		if _, ok := r.seen[dedupKey]; ok {
			return
		}
		r.seen[dedupKey] = struct{}{}
		r.rep.Summary.Entities++
		r.checkFrameworkName(kind, resourceName, sourcePath)
		return
	}

	// The kind the diff already identified — from the docs directory, the
	// flat filename prefix or the split registration — picks the SDKv2 map
	// and the docs directory here. The data-source kind goes straight to
	// DataSourcesMap and d/; the resource kind keeps the historical
	// resource-first lookup with the data-source fallback.
	isResource := kind != splitlayout.KindDataSource
	docsPath := "website/docs/r/"
	if !isResource {
		docsPath = "website/docs/d/"
	}
	var schemaAttrs Schema
	var ok bool
	if isResource {
		schemaAttrs, ok = r.owner.SDKv2Resource(resourceName)
		if !ok {
			name := strings.TrimPrefix(resourceName, "data_source_")
			schemaAttrs, ok = r.owner.SDKv2DataSource(name)
			if ok {
				resourceName = name
				isResource = false
				docsPath = "website/docs/d/"
			}
		}
	} else {
		name := strings.TrimPrefix(resourceName, "data_source_")
		schemaAttrs, ok = r.owner.SDKv2DataSource(name)
		if ok {
			resourceName = name
		}
	}
	// The key carries the class the lookup settled on rather than the
	// arrival's: once the fallback rewrote a resource-kind arrival into its
	// data-source identity, both arrivals collapse into one check.
	effectiveKind := kind
	if !isResource {
		effectiveKind = splitlayout.KindDataSource
	}
	dedupKey := string(effectiveKind) + "\x00" + strings.TrimPrefix(resourceName, "data_source_")
	if _, ok := r.seen[dedupKey]; ok {
		return
	}
	r.seen[dedupKey] = struct{}{}
	r.rep.Summary.Entities++
	page := docsPagePath(resourceName, docsPath)
	if !ok {
		r.add(page, 0, doccheck.SeverityError, fmt.Sprintf("resource %s is not found in the provider ResourceMap", resourceName))
		r.rep.Summary.Unresolved++
		r.fail(resourceName)
		return
	}
	docsAttrs, duplicates, err := parseResourceDocs(resourceName, docsPath, isResource, schemaAttrs.Keys())
	if err != nil {
		r.add(page, 0, doccheck.SeverityError, fmt.Sprintf("parsing the resource %s docs failed: %s", resourceName, err))
		r.rep.Summary.DocsUnreadable++
		r.fail(resourceName)
		return
	}
	r.recordDuplicates(page, duplicates, schemaAttrs, docsAttrs)
	r.finish(resourceName, page, compareAttributes(docsAttrs, schemaAttrs))
	if r.semantic {
		var docsTimeouts map[string]DocsTimeout
		if isResource {
			docsTimeouts, _ = parseTimeoutsDocs(resourceName, docsPath)
		}
		r.applySDKv2PossibleValues(schemaAttrs, resourceName, sourcePath)
		r.finishSemantic(page, compareSemantics(schemaAttrs, docsAttrs, docsTimeouts, isResource))
	}
}

// checkFrameworkName checks a framework-native entity. Its schema lives
// outside the SDKv2 runtime maps, so it is parsed from the declaration in the
// implementation file; the registration reverse-lookup supplies that file and
// wins over a diff-supplied path that disagrees with it. The file granularity
// is guarded: a file declaring several entities' factories cannot isolate
// their schemas, so the entity fails rather than being compared with the
// union of their attributes.
func (r *runner) checkFrameworkName(kind splitlayout.Kind, resourceName, sourcePath string) {
	resolved := splitlayout.FrameworkFindByKindAndTypeName(kind, resourceName)
	if resolved != nil {
		if sourcePath != "" && sourcePath != resolved.ImplPath {
			r.add(sourcePath, 0, doccheck.SeverityWarning, fmt.Sprintf("the diff supplied %s as the implementation of %s (%s) but the registration resolves to %s; using the registered implementation", sourcePath, resourceName, kind, resolved.ImplPath))
		}
		sourcePath = resolved.ImplPath
	}
	r.rep.Summary.FrameworkChecked++
	page := docsPagePath(resourceName, frameworkDocsDir(kind))
	if sourcePath == "" {
		r.add(page, 0, doccheck.SeverityError, fmt.Sprintf("cannot locate the implementation of the framework entity %s, so its docs cannot be compared", resourceName))
		r.rep.Summary.Unresolved++
		r.fail(resourceName)
		return
	}
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		r.add(sourcePath, 0, doccheck.SeverityError, fmt.Sprintf("reading the framework entity %s implementation %s failed: %s", resourceName, sourcePath, err))
		r.rep.Summary.SchemaUnreadable++
		r.fail(resourceName)
		return
	}
	declared, err := splitlayout.FrameworkFactoriesDeclaredIn(sourcePath, source)
	if err != nil {
		r.add(sourcePath, 0, doccheck.SeverityError, fmt.Sprintf("verifying which framework entities %s declares failed: %s; the docs of %s cannot be compared", sourcePath, err, resourceName))
		r.rep.Summary.SchemaUnreadable++
		r.fail(resourceName)
		return
	}
	// The guard counts distinct factories, not registrations: alias
	// registrations legitimately reuse one factory for several type names,
	// and a file declaring one constructor exposes exactly that one schema.
	declaredFactories := make(map[string]struct{}, len(declared))
	entityDeclared := false
	declaredNames := make([]string, 0, len(declared))
	for _, e := range declared {
		declaredFactories[e.Factory] = struct{}{}
		declaredNames = append(declaredNames, string(e.Kind)+" "+e.TypeName)
		if e.Kind == kind && e.TypeName == resourceName {
			entityDeclared = true
		}
	}
	if len(declaredFactories) > 1 {
		r.add(sourcePath, 0, doccheck.SeverityError, fmt.Sprintf("the implementation %s declares the factories of several framework entities (%s); their schemas share one file and cannot be isolated, so the docs of %s cannot be compared", sourcePath, strings.Join(declaredNames, ", "), resourceName))
		r.rep.Summary.SchemaUnreadable++
		r.fail(resourceName)
		return
	}
	if len(declaredFactories) == 1 && !entityDeclared {
		r.add(sourcePath, 0, doccheck.SeverityError, fmt.Sprintf("the only framework factory declared in %s belongs to other entities (%s), not to %s (%s); the file's schema cannot stand in for this entity, so its docs cannot be compared", sourcePath, strings.Join(declaredNames, ", "), resourceName, kind))
		r.rep.Summary.SchemaUnreadable++
		r.fail(resourceName)
		return
	}
	parsed := frameworkschema.Parse(string(source))
	if len(parsed) == 0 {
		r.add(sourcePath, 0, doccheck.SeverityError, fmt.Sprintf("%s declares no framework schema attribute in %s: the declaration is absent or not a static map, so its docs cannot be compared", resourceName, sourcePath))
		r.rep.Summary.SchemaUnreadable++
		r.fail(resourceName)
		return
	}
	schemaAttrs := FlattenFrameworkSchema(parsed)
	docsAttrs, duplicates, err := parseResourceDocs(resourceName, frameworkDocsDir(kind), kind == splitlayout.KindResource, schemaAttrs.Keys())
	if err != nil {
		r.add(page, 0, doccheck.SeverityError, fmt.Sprintf("parsing the resource %s docs failed: %s", resourceName, err))
		r.rep.Summary.DocsUnreadable++
		r.fail(resourceName)
		return
	}
	r.recordDuplicates(page, duplicates, schemaAttrs, docsAttrs)
	r.finish(resourceName, page, compareAttributes(docsAttrs, schemaAttrs))
	if r.semantic {
		// Framework timeouts live behind an external block the static parser
		// cannot read, so only defaults and value domains are reconciled.
		r.finishSemantic(page, compareSemantics(schemaAttrs, docsAttrs, nil, false))
	}
}

// checkDeletedPages fails a docs page removed while its entity stays
// registered. Entity removal in the split layout is expressed by dropping a
// registration entry, not by deleting a file, so this pass covers the
// direction that does surface in a diff — the page going away first.
func (r *runner) checkDeletedPages(changes []doccheck.FileChange) {
	deletedPages := make(map[string]struct{})
	for _, change := range changes {
		if change.Status != doccheck.StatusDeleted {
			continue
		}
		path := change.Path
		if path == "" {
			path = change.OldPath
		}
		if !fileDocsRegex.MatchString(path) {
			continue
		}
		kind, ok := kindFromDocsDir(path)
		if !ok {
			r.add(path, 0, doccheck.SeverityError, fmt.Sprintf("deleted docs page %s lives in no directory this checker maps to a kind", path))
			r.fail(path)
			continue
		}
		entity := entityFromDocsPage(path)
		dedupKey := string(kind) + "\x00" + entity
		if _, ok := deletedPages[dedupKey]; ok {
			continue
		}
		deletedPages[dedupKey] = struct{}{}
		if !r.registered(kind, entity) {
			continue
		}
		r.add(path, 0, doccheck.SeverityError, fmt.Sprintf("docs page %s is deleted but %s is still registered", path, entity))
		r.fail(entity)
	}
}

// registered reports whether any registration still declares the entity of
// the given kind. List resources share r/ with managed resources, so an r/
// page checks both kinds; a same-named registration of another kind must not
// block the deletion of a data source page.
func (r *runner) registered(kind splitlayout.Kind, entity string) bool {
	frameworkNames := r.owner.FrameworkNames()
	kinds := []splitlayout.Kind{kind}
	if kind == splitlayout.KindResource {
		kinds = append(kinds, splitlayout.KindListResource)
	}
	for _, candidate := range kinds {
		if _, ok := frameworkNames[candidate][entity]; ok {
			return true
		}
	}
	if kind == splitlayout.KindResource {
		_, ok := r.owner.SDKv2Resource(entity)
		return ok
	}
	if kind == splitlayout.KindDataSource {
		_, ok := r.owner.SDKv2DataSource(entity)
		return ok
	}
	return false
}

// kindFromDocsDir maps the docs directory segment a page lives in to the kind
// of entity it documents. The directory is the authority the checker has for
// a docs-only path: a page under r/ documents the resource of that name, one
// under d/ the data source, and the same page name can exist under both.
func kindFromDocsDir(path string) (splitlayout.Kind, bool) {
	segments := strings.Split(path, "/")
	if len(segments) != 4 {
		return "", false
	}
	switch segments[2] {
	case "r":
		return splitlayout.KindResource, true
	case "d":
		return splitlayout.KindDataSource, true
	case "ephemeral-resources":
		return splitlayout.KindEphemeral, true
	case "actions":
		return splitlayout.KindAction, true
	case "list-resources":
		return splitlayout.KindListResource, true
	}
	return "", false
}

// frameworkDispatch resolves the framework kind to check one name under. The
// diff's own kind is the authority when the name is registered under it, and
// the one exception is a list resource, whose page lives under r/: a
// resource-kind arrival of a name registered only as a list resource still
// dispatches to that registration. Every other cross-kind substitution would
// compare the diff's page against a different entity.
func frameworkDispatch(frameworkNames map[splitlayout.Kind]map[string]struct{}, kind splitlayout.Kind, name string) (splitlayout.Kind, bool) {
	if _, ok := frameworkNames[kind][name]; ok {
		return kind, true
	}
	var registered []splitlayout.Kind
	for k, names := range frameworkNames {
		if _, ok := names[name]; ok {
			registered = append(registered, k)
		}
	}
	if len(registered) == 1 && kind == splitlayout.KindResource && registered[0] == splitlayout.KindListResource {
		return registered[0], true
	}
	return "", false
}

// frameworkDocsDir maps a registration kind to the docs directory that
// documents it.
func frameworkDocsDir(kind splitlayout.Kind) string {
	switch kind {
	case splitlayout.KindDataSource:
		return "website/docs/d/"
	case splitlayout.KindEphemeral:
		return "website/docs/ephemeral-resources/"
	case splitlayout.KindAction:
		return "website/docs/actions/"
	case splitlayout.KindListResource:
		return "website/docs/list-resources/"
	default:
		return "website/docs/r/"
	}
}

// entityFromDocsPage derives the entity a docs page documents. The page name
// is the only link the gate has from a removed markdown file back to a
// resource or data source.
func entityFromDocsPage(path string) string {
	return "alicloud_" + strings.TrimSuffix(filepath.Base(path), ".html.markdown")
}

// docsPagePath builds the docs page path parseResourceDocs reads: docsPath
// (with its trailing slash) plus the entity name after the alicloud_ prefix.
func docsPagePath(resourceName, docsPath string) string {
	parts := strings.Split(resourceName, "alicloud_")
	if len(parts) < 2 {
		return docsPath
	}
	return docsPath + parts[1] + ".html.markdown"
}
