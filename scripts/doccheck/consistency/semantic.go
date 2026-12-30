package consistency

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/splitlayout"
)

// SemanticRuleID is stamped on the semantic reconciliation findings. It is
// kept apart from RuleID so the legacy-compatible comparison keeps its exact
// output when the semantic stage is enabled.
const SemanticRuleID = "doc/consistency-semantic"

// compareSemantics reconciles the semantic claims a docs page makes against
// the schema: documented default values, the Timeouts section operations and
// defaults, and the enum value domain. checkTimeouts is false for framework
// entities, whose timeouts block is not statically readable.
func compareSemantics(schema Schema, docs map[string]DocsAttribute, timeouts map[string]DocsTimeout, checkTimeouts bool) []finding {
	var findings []finding
	findings = append(findings, compareDefaults(schema, docs)...)
	if checkTimeouts {
		findings = append(findings, compareTimeouts(schema, timeouts)...)
	}
	findings = append(findings, comparePossibleValues(schema, docs)...)
	return findings
}

var (
	// docDefaultBacktickRe matches the documented default spellings that quote
	// the value: "Defaults to `x`", "Default to `x`", "Default value: `x`",
	// "Default value is `x`", "Default: `x`". The leading guard keeps the word
	// "default" inside an inline code span ("a value of `default`") from being
	// read as a default declaration.
	docDefaultBacktickRe = regexp.MustCompile("(?i)(?:^|[^`\\w])default(?:s|\\s+values?)?(?:\\s+(?:to|is))?\\s*:?\\s*`([^`]+)`")
	// docDefaultLiteralRe matches unquoted boolean and numeric defaults.
	docDefaultLiteralRe = regexp.MustCompile("(?i)(?:^|[^`\\w])defaults?\\s+to\\s+(true|false|-?\\d+(?:\\.\\d+)?)\\b")
	// docValidValuesRe captures the inline value list that follows a value
	// domain lead-in. The capture stops at the first period so trailing prose
	// ("Default to `x`.") is not folded into the list.
	docValidValuesRe = regexp.MustCompile("(?i)(?:valid|supported|possible|allowed)\\s+values?\\s*[:：]\\s*([^.\\n]*)")
	backtickTokenRe  = regexp.MustCompile("`([^`]+)`")
	// docMarkdownEscapeRe matches backslash-escaped punctuation in docs prose,
	// e.g. "x86\\_64", which would otherwise not equal the schema literal.
	docMarkdownEscapeRe = regexp.MustCompile(`\\([_*\-])`)
)

// extractDocDefault returns the first literal default documented in desc.
func extractDocDefault(desc string) (string, bool) {
	if m := docDefaultBacktickRe.FindStringSubmatch(desc); m != nil {
		return strings.TrimSpace(m[1]), true
	}
	if m := docDefaultLiteralRe.FindStringSubmatch(desc); m != nil {
		return m[1], true
	}
	return "", false
}

func normalizeDefaultValue(v string) string {
	v = docMarkdownEscapeRe.ReplaceAllString(strings.TrimSpace(v), "$1")
	v = strings.Trim(v, "`\"'")
	v = strings.TrimRight(v, ".")
	return strings.TrimSpace(v)
}

// defaultValuesEqual compares a schema default with the documented default:
// quoting and a trailing period are ignored, booleans compare
// case-insensitively and numbers numerically.
func defaultValuesEqual(schemaVal, docVal string) bool {
	a, b := normalizeDefaultValue(schemaVal), normalizeDefaultValue(docVal)
	if a == b {
		return true
	}
	if (a == "true" || a == "false") && strings.EqualFold(a, b) {
		return true
	}
	fa, ea := strconv.ParseFloat(a, 64)
	fb, eb := strconv.ParseFloat(b, 64)
	return ea == nil && eb == nil && fa == fb
}

// compareDefaults reconciles documented defaults with the schema default in
// both directions. Attributes whose default is computed at runtime
// (DefaultFunc) are skipped in the docs-only direction because the computed
// value cannot be read from the schema.
func compareDefaults(schema Schema, docs map[string]DocsAttribute) []finding {
	keys := make([]string, 0, len(schema))
	for key := range schema {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var findings []finding
	for _, key := range keys {
		if _, ok := skippedSchemaKeys[key]; ok {
			continue
		}
		if key == "id" || key == "timeouts" || strings.HasPrefix(key, "timeouts.") {
			continue
		}
		attr := schema[key]
		doc, ok := docs[key]
		if !ok {
			continue
		}
		docVal, hasDoc := extractDocDefault(doc.Description)
		switch {
		case attr.HasDefault:
			if !hasDoc {
				findings = append(findings, finding{Line: doc.Line, Message: fmt.Sprintf("'%s' schema declares default %q but the docs do not document it", key, attr.Default)})
				continue
			}
			if !defaultValuesEqual(attr.Default, docVal) {
				findings = append(findings, finding{Line: doc.Line, Message: fmt.Sprintf("'%s' default value mismatch: schema %q, docs %q", key, attr.Default, docVal)})
			}
		case attr.HasDefaultFunc, attr.Computed:
			// Computed at runtime: a DefaultFunc or a Computed attribute can be
			// filled by the provider or the API when omitted, so a documented
			// default cannot be contradicted statically.
		case hasDoc:
			findings = append(findings, finding{Line: doc.Line, Message: fmt.Sprintf("'%s' docs declare default %q but the schema declares no default", key, docVal)})
		}
	}
	return findings
}

// compareTimeouts reconciles the Timeouts section operations and defaults
// with the schema's declared operations in both directions.
func compareTimeouts(schema Schema, docs map[string]DocsTimeout) []finding {
	var findings []finding
	for _, op := range []string{"create", "read", "update", "delete"} {
		attr, inSchema := schema["timeouts."+op]
		docT, inDocs := docs[op]
		switch {
		case inSchema && !inDocs:
			findings = append(findings, finding{Message: fmt.Sprintf("timeout operation '%s' is declared by the schema but missing from the docs Timeouts section", op)})
		case !inSchema && inDocs:
			findings = append(findings, finding{Line: docT.Line, Message: fmt.Sprintf("timeout operation '%s' is documented in the Timeouts section but not declared by the schema", op)})
		case inSchema && inDocs:
			if attr.HasDefault && docT.HasDefault && attr.Default != docT.Default.String() {
				findings = append(findings, finding{Line: docT.Line, Message: fmt.Sprintf("timeout operation '%s' default mismatch: schema %s, docs %s", op, attr.Default, docT.Default)})
			}
		}
	}
	return findings
}

// extractDocValueDomain returns the enum values a docs bullet lists after a
// "Valid values:" style lead-in. Ranges ("`a` to `z`") and lead-ins without
// backticked tokens are not statically comparable and are skipped.
func extractDocValueDomain(desc string) ([]string, bool) {
	m := docValidValuesRe.FindStringSubmatch(desc)
	if m == nil {
		return nil, false
	}
	segment := m[1]
	lower := strings.ToLower(segment)
	if strings.Contains(lower, " to ") || strings.Contains(segment, "~") {
		return nil, false
	}
	matches := backtickTokenRe.FindAllStringSubmatch(segment, -1)
	if len(matches) == 0 {
		return nil, false
	}
	vals := make([]string, 0, len(matches))
	for _, match := range matches {
		vals = append(vals, match[1])
	}
	return vals, true
}

func uniqueSortedValues(vals []string) []string {
	seen := make(map[string]struct{}, len(vals))
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

func sameValueSet(a, b []string) bool {
	au, bu := uniqueSortedValues(a), uniqueSortedValues(b)
	if len(au) != len(bu) {
		return false
	}
	for i := range au {
		if au[i] != bu[i] {
			return false
		}
	}
	return true
}

// comparePossibleValues reconciles a statically readable schema enum domain
// with the values the docs list, when both sides are available.
func comparePossibleValues(schema Schema, docs map[string]DocsAttribute) []finding {
	keys := make([]string, 0, len(schema))
	for key := range schema {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var findings []finding
	for _, key := range keys {
		attr := schema[key]
		if len(attr.PossibleValues) == 0 {
			continue
		}
		doc, ok := docs[key]
		if !ok {
			continue
		}
		docVals, ok := extractDocValueDomain(doc.Description)
		if !ok {
			continue
		}
		if sameValueSet(attr.PossibleValues, docVals) {
			continue
		}
		findings = append(findings, finding{
			Line: doc.Line,
			Message: fmt.Sprintf("'%s' value domain differs from the schema: schema [%s], docs [%s]",
				key, strings.Join(uniqueSortedValues(attr.PossibleValues), ", "), strings.Join(uniqueSortedValues(docVals), ", ")),
		})
	}
	return findings
}

// finishSemantic appends the semantic findings as warnings under
// SemanticRuleID. Warnings keep the stage report-only: the exit decision
// still comes from the legacy-compatible comparison until the S4 findings
// are cleared and promoted to errors.
func (r *runner) finishSemantic(page string, findings []finding) {
	for _, f := range findings {
		r.rep.Results = append(r.rep.Results, doccheck.Result{
			Rule:     SemanticRuleID,
			Path:     page,
			Line:     f.Line,
			Severity: doccheck.SeverityWarning,
			Message:  f.Message,
		})
		r.rep.Summary.Semantic++
	}
}

// sdkv2Target locates the implementation of one SDKv2 registration.
type sdkv2Target struct {
	product string
	factory string
}

// sdkv2PossibleValues returns the statically parsed enum domains of the
// entity's SDKv2 implementation, resolving the implementation file through
// the split-layout registrations when the diff did not name it.
func (r *runner) sdkv2PossibleValues(resourceName, sourcePath string) map[string][]string {
	impl := sourcePath
	if impl == "" {
		impl = r.findSDKv2Impl(resourceName)
	}
	if impl == "" {
		return nil
	}
	if vals, ok := r.enumCache[impl]; ok {
		return vals
	}
	if r.enumCache == nil {
		r.enumCache = map[string]map[string][]string{}
	}
	src, err := os.ReadFile(impl)
	if err != nil {
		r.enumCache[impl] = nil
		return nil
	}
	vals := parseSDKv2PossibleValues(src)
	r.enumCache[impl] = vals
	return vals
}

// findSDKv2Impl resolves an SDKv2 type name to its implementation file via
// the service registrations, building the name index once per run.
func (r *runner) findSDKv2Impl(typeName string) string {
	if !r.sdkv2IndexBuilt {
		r.sdkv2IndexBuilt = true
		r.sdkv2Impls = map[string]sdkv2Target{}
		registers, err := splitlayout.RegisterPaths()
		if err == nil {
			for _, register := range registers {
				src, rerr := os.ReadFile(register)
				if rerr != nil {
					continue
				}
				product, _ := splitlayout.IsServiceRegister(register)
				for _, entry := range splitlayout.SDKRegisterEntries(src) {
					if _, exists := r.sdkv2Impls[entry.TypeName]; !exists {
						r.sdkv2Impls[entry.TypeName] = sdkv2Target{product: product, factory: entry.Factory}
					}
				}
			}
		}
	}
	target, ok := r.sdkv2Impls[typeName]
	if !ok {
		return ""
	}
	files, err := filepath.Glob(splitlayout.PackageDir(target.product) + "/*.go")
	if err != nil {
		return ""
	}
	needle := regexp.MustCompile(`(?m)^func\s+` + regexp.QuoteMeta(target.factory) + `\s*\(`)
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, "register.go") {
			continue
		}
		src, rerr := os.ReadFile(file)
		if rerr != nil {
			continue
		}
		if needle.Match(src) {
			return file
		}
	}
	return ""
}

// applySDKv2PossibleValues merges the statically parsed enum domains into
// the flattened schema so comparePossibleValues sees one shape for both
// dialects.
func (r *runner) applySDKv2PossibleValues(schema Schema, resourceName, sourcePath string) {
	for key, vals := range r.sdkv2PossibleValues(resourceName, sourcePath) {
		if attr, ok := schema[key]; ok {
			attr.PossibleValues = vals
			schema[key] = attr
		}
	}
}
