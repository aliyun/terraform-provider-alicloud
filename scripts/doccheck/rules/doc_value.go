package rules

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/docmodel"
)

// DocValue ports scripts/ci/doc_value_gate.py: an argument bullet whose
// attribute name implies a value domain or a structured payload must state the
// accepted values, the default, an explicit example, or point to the
// authoritative list. In diff mode it judges only added argument bullets; in
// --all mode it audits every argument bullet of the page. Both top-level
// bullets and bullets inside a ### `block` section (the block separated from the
// section by a --- thematic break) are judged.
//
// Parameters written as markdown tables (the legacy gate only understood
// bullets) are judged the same way: a table inside Argument Reference whose
// first header cell names a parameter column and whose rows start with an
// inline-code attribute name contributes argument entries.
type DocValue struct{}

func (DocValue) ID() string           { return "doc/doc-value" }
func (DocValue) UsesAddedLines() bool { return true }

var (
	// docValueBullet matches an argument bullet (top-level or inside a ###
	// block) and captures the attribute name and the first line of its
	// description.
	docValueBullet  = regexp.MustCompile("^\\* `([^`]+)` - (.*)$")
	docValueDefault = regexp.MustCompile(`(?i)\bdefault\s+value\s*[:：]|\bdefaults?\s+to\b|\bdefault\s+(is|of)\b|\bdefault\s*[:：]`)
	// docValueValidCore is doc_value_gate's VALID expression without its
	// lookbehind alternative; docValueValidColon covers that alternative with
	// the lookbehind applied by hand, because RE2 has no lookaround.
	docValueValidCore = regexp.MustCompile(`(?i)\b(valid|supported|allowed|possible|available|optional)\s+(values?|options?)\b|\bvalue\s+options?\b|\boptions?\s+(are|is|include)\b|\b(one|must\s+be\s+one|can\s+be\s+one)\s+of\b`)
	// docValueValidColon is the lookbehind alternative `(?<!default )\bvalue\s*[:：]`.
	docValueValidColon = regexp.MustCompile(`(?i)\bvalue\s*[:：]`)
	docValueExample    = regexp.MustCompile(`(?i)\bfor\s+example\b|\be\.g\.|\bsuch\s+as\b|\bexample\s*[:：]`)
	docValueReference  = regexp.MustCompile(`(?i)for\s+(more\s+)?details[^.]*\bsee\b|\brefer\s+to\b|see\s+\[[^\]]*(type|value|option|format|documentation|api|spec)[^\]]*\]|see\s+\[[^\]]*\]\(#[^)]+\)`)
	docValueSubul      = regexp.MustCompile("(?m)^\\s+[-*] (`[^`]+`|[0-9]+[:：]|[A-Z][A-Za-z0-9_.-]*[:：])")
	docValueCodeToken  = regexp.MustCompile("`([^`\\s]{1,40})`")

	// docValueTableName matches a table cell that holds exactly one
	// inline-code token, the shape of a table parameter name.
	docValueTableName = regexp.MustCompile("^`([^`\\s]+)`$")

	// docValueParamHeader reports whether the first header cell of a table
	// names a parameter column; tables such as "Value | Brand" or
	// "MetricName | Dimensions" document values, not arguments.
	docValueParamHeaders = map[string]bool{
		"key": true, "parameter": true, "argument": true, "name": true,
		"field": true, "property": true, "attribute": true,
	}

	docValueSelfEvident = regexp.MustCompile(`(_name|_names|_id|_ids|_regex|_type_ref|output_file)$`)
	docValueValueDomain = regexp.MustCompile(`(^|_)(type|types|status|statuses|mode|modes|strategy|level|category|kind|class|state|protocol|engine|action|scene|grade|tier|priority|format|unit|period|cycle)$`)
	docValueStructured  = regexp.MustCompile(`(^|_)(config|configuration|conf|policy|template|body|metadata|props|property|properties|setting|settings|params|parameters|options|spec|json|script|user_data|rule|rules|extension|extend|extra|vars|variables|mapping|schema|content)$`)

	docValueNamingExempt = map[string]bool{
		"description": true, "name": true, "names": true, "bucket": true, "namespace": true, "project": true, "domain": true,
		"lang": true, "title": true, "remark": true, "remarks": true, "comment": true, "label": true, "labels": true,
	}
)

func needsValueDomain(attr string) bool {
	if docValueSelfEvident.MatchString(attr) || docValueNamingExempt[attr] {
		return false
	}
	return docValueValueDomain.MatchString(attr) || docValueStructured.MatchString(attr)
}

// validValueColon applies `(?<!default )\bvalue\s*[:：]`: a "value:" driven by
// "default value:" states the default, not the value domain.
func validValueColon(text string) bool {
	for _, loc := range docValueValidColon.FindAllStringIndex(text, -1) {
		if start := loc[0]; start >= len("default ") &&
			strings.EqualFold(text[start-len("default "):start], "default ") {
			continue
		}
		return true
	}
	return false
}

// docValueDocumented reports whether the block states its value domain, a
// default, an example, an authoritative reference, a sub-list, or at least
// two distinct code tokens.
func docValueDocumented(block string) bool {
	if docValueValidCore.MatchString(block) || validValueColon(block) {
		return true
	}
	if docValueSubul.MatchString(block) || docValueDefault.MatchString(block) ||
		docValueExample.MatchString(block) || docValueReference.MatchString(block) {
		return true
	}
	seen := map[string]bool{}
	for _, match := range docValueCodeToken.FindAllStringSubmatch(block, -1) {
		seen[match[1]] = true
	}
	return len(seen) >= 2
}

type argBullet struct {
	name string
	line int
	desc string
}

// argBullets is the parsed Argument Reference section: order lists every
// argument bullet in document order and byLine maps each bullet line to its
// full description, so diff mode can judge an added bullet without mixing it up
// with a same-named attribute in another block.
type argBullets struct {
	byLine map[int]argBullet
	order  []argBullet
}

// parseArgBullets maps Argument Reference bullets, including bullets inside a
// ### `block` section, to their full description. A --- separator or a new
// bullet ends the previous description.
func parseArgBullets(lines []string) argBullets {
	out := argBullets{byLine: map[int]argBullet{}}
	inArg := false
	curActive := false
	curName := ""
	curLine := 0
	var curDesc []string
	flush := func() {
		if !curActive {
			return
		}
		desc := strings.Join(curDesc, "\n")
		bullet := argBullet{name: curName, line: curLine, desc: desc}
		out.byLine[curLine] = bullet
		out.order = append(out.order, bullet)
		curActive = false
		curName = ""
		curLine = 0
		curDesc = nil
	}
	for idx, line := range lines {
		if strings.HasPrefix(line, "## ") {
			flush()
			inArg = strings.TrimSpace(line) == "## Argument Reference"
			continue
		}
		if strings.HasPrefix(line, "### ") {
			flush()
			continue
		}
		if !inArg {
			continue
		}
		if match := docValueBullet.FindStringSubmatch(line); match != nil {
			flush()
			curActive = true
			curName = match[1]
			curLine = idx + 1
			curDesc = []string{match[2]}
			continue
		}
		if curActive {
			if strings.HasPrefix(line, "* ") || strings.HasPrefix(line, "---") {
				flush()
			} else {
				curDesc = append(curDesc, line)
			}
		}
	}
	flush()
	return out
}

// parseArgTables returns the parameter rows of markdown tables inside the
// Argument Reference section. A parameter table has a parameter-column header
// in its first cell (Key, Parameter, Argument, Name, Field, Property or
// Attribute) and inline-code parameter names in the first cell of its rows.
// Tables that document values or metric names carry those words in the header
// and are left alone.
func parseArgTables(doc *docmodel.Doc) []argBullet {
	if doc == nil {
		return nil
	}
	var out []argBullet
	for _, tbl := range doc.Tables {
		if sectionTitleAtLevel(doc, tbl.Line, 2) != "Argument Reference" {
			continue
		}
		if len(tbl.Header) == 0 {
			continue
		}
		header := strings.ToLower(strings.Trim(strings.TrimSpace(tbl.Header[0]), "`"))
		if !docValueParamHeaders[header] {
			continue
		}
		for line := tbl.Line + 2; line <= tbl.EndLine; line++ {
			cells := splitMarkdownTableRow(doc.Line(line))
			if len(cells) < 2 {
				continue
			}
			match := docValueTableName.FindStringSubmatch(cells[0])
			if match == nil {
				continue
			}
			out = append(out, argBullet{
				name: match[1],
				line: line,
				desc: strings.Join(cells[1:], " | "),
			})
		}
	}
	return out
}

// sectionTitleAtLevel returns the title of the level-2 section enclosing line.
func sectionTitleAtLevel(doc *docmodel.Doc, line, level int) string {
	for sec := doc.SectionAt(line); sec != nil; sec = sec.Parent {
		if sec.Level == level {
			return sec.Title
		}
	}
	return ""
}

// splitMarkdownTableRow splits one raw table row into trimmed cells. Raw
// lines are read instead of the AST cells so inline-code backticks stay
// visible to docValueDocumented.
func splitMarkdownTableRow(line string) []string {
	s := strings.TrimSpace(line)
	if !strings.HasPrefix(s, "|") {
		return nil
	}
	s = strings.TrimSuffix(strings.TrimPrefix(s, "|"), "|")
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func (DocValue) Check(ctx *doccheck.Context) []doccheck.Result {
	doc := ctx.Doc
	if doc == nil {
		return nil
	}
	// The legacy gate measured only published .markdown pages.
	if !strings.HasSuffix(doc.Path, ".markdown") {
		return nil
	}
	var (
		parsed   argBullets
		haveArgs bool
	)
	args := func() argBullets {
		if !haveArgs {
			parsed = parseArgBullets(doc.Lines())
			haveArgs = true
		}
		return parsed
	}
	var (
		tableRows  map[int]argBullet
		haveTables bool
	)
	argTables := func() map[int]argBullet {
		if !haveTables {
			tableRows = map[int]argBullet{}
			for _, row := range parseArgTables(doc) {
				tableRows[row.line] = row
			}
			haveTables = true
		}
		return tableRows
	}
	var results []doccheck.Result
	report := func(line int, attr, desc string) {
		results = append(results, doccheck.Result{
			Line:     line,
			Severity: doccheck.SeverityError,
			Message: fmt.Sprintf("`%s` adds no documented value domain, default, example or authoritative reference: %s",
				attr, firstDescriptionLine(desc)),
		})
	}

	if ctx.Mode == doccheck.ModeDiff {
		for _, line := range ctx.AddedLines() {
			if match := docValueBullet.FindStringSubmatch(doc.Line(line)); match != nil {
				attr := match[1]
				if !needsValueDomain(attr) {
					continue
				}
				bullet, ok := args().byLine[line]
				if !ok || docValueDocumented(bullet.desc) {
					continue
				}
				report(line, attr, bullet.desc)
				continue
			}
			if row, ok := argTables()[line]; ok {
				if !needsValueDomain(row.name) || docValueDocumented(row.desc) {
					continue
				}
				report(row.line, row.name, row.desc)
			}
		}
		return results
	}

	entries := append([]argBullet{}, args().order...)
	entries = append(entries, parseArgTables(doc)...)
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].line < entries[j].line })
	for _, entry := range entries {
		if !needsValueDomain(entry.name) || docValueDocumented(entry.desc) {
			continue
		}
		report(entry.line, entry.name, entry.desc)
	}
	return results
}

// firstDescriptionLine returns the first line of a description, cut to the
// legacy 160-character diagnostic preview.
func firstDescriptionLine(desc string) string {
	first := ""
	if lines := strings.Split(desc, "\n"); len(lines) > 0 {
		first = lines[0]
	}
	if runes := []rune(first); len(runes) > 160 {
		first = string(runes[:160])
	}
	return first
}
