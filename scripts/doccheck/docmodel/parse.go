package docmodel

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"gopkg.in/yaml.v3"
)

var (
	// fenceOpenRe matches an opening (or closing) fenced code block after any
	// blockquote prefixes were stripped.
	fenceOpenRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
	// bulletLineRe captures the indentation, marker and first-line text of a
	// list item, matching the shape provider docs use for argument entries.
	bulletLineRe = regexp.MustCompile(`^([ \t]*)([*+-]|\d+[.)])[ \t]+(.*)$`)
	// inlineCodeRe captures the first inline code token on a bullet line.
	inlineCodeRe = regexp.MustCompile("`([^`]+)`")

	noteMarkerRe  = regexp.MustCompile(`^\s*(->|~>)\s+\*\*(NOTE|WARNING|DEPRECATED):\*\*`)
	noteStrongRe  = regexp.MustCompile(`\*\*(NOTE|WARNING|DEPRECATED):\*\*`)
	noteCodeRe    = regexp.MustCompile("`(NOTE|WARNING|DEPRECATED)`")
	noteArrowKind = regexp.MustCompile(`(?:->|~>)\s+\*\*(NOTE|WARNING|DEPRECATED):\*\*`)
)

// Parse builds the documentation model for src. path is recorded verbatim
// (slash-normalized) and is not used to read anything from disk.
func Parse(path string, src []byte) (*Doc, error) {
	src = bytes.TrimPrefix(src, []byte("\xef\xbb\xbf"))
	lines := splitLines(string(src))
	doc := &Doc{
		Path:        filepath.ToSlash(path),
		NumLines:    len(lines),
		Sections:    []*Section{},
		Headings:    []Heading{},
		Bullets:     []Bullet{},
		Notes:       []Note{},
		Fences:      []Fence{},
		Tables:      []Table{},
		Links:       []LinkRef{},
		InlineCodes: []InlineCode{},
		lines:       lines,
		kinds:       make([]LineKind, len(lines)),
		hasSrc:      true,
	}
	for i := range doc.kinds {
		doc.kinds[i] = LineProse
	}

	p := &parserCtx{
		doc:         doc,
		fenceByLine: map[int]bool{},
	}
	p.parseFrontmatter()
	p.scanFences()
	for i := range doc.kinds {
		if doc.kinds[i] == LineProse && strings.TrimSpace(lines[i]) == "" {
			doc.kinds[i] = LineBlank
		}
	}
	p.parseBody()
	doc.buildSections()
	doc.backfillBullets()
	p.scanNotes()
	// Fenced blocks come from the raw scan first and indented blocks from
	// the AST walk second; restore document order for a stable model.
	sort.SliceStable(doc.Fences, func(i, j int) bool {
		if doc.Fences[i].Line != doc.Fences[j].Line {
			return doc.Fences[i].Line < doc.Fences[j].Line
		}
		return doc.Fences[i].EndLine < doc.Fences[j].EndLine
	})
	if doc.NumLines > 0 {
		doc.root.EndLine = doc.NumLines
	}
	return doc, nil
}

// ParseFile reads and parses one documentation page from disk.
func ParseFile(path string) (*Doc, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(path, b)
}

// splitLines splits src into logical lines. CRLF and CR are normalized, and a
// trailing newline does not produce an extra empty line.
func splitLines(src string) []string {
	if src == "" {
		return nil
	}
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	lines := strings.Split(src, "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines
}

type parserCtx struct {
	doc         *Doc
	body        []byte
	fmEnd       int // number of lines consumed by frontmatter
	fenceByLine map[int]bool
}

func (p *parserCtx) parseFrontmatter() {
	lines := p.doc.lines
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if t == "---" || t == "..." {
			end = i
			break
		}
	}
	if end < 0 {
		return
	}
	fm := &Frontmatter{
		StartLine: 1,
		EndLine:   end + 1,
		Raw:       strings.Join(lines[:end+1], "\n"),
		Fields:    parseFrontmatterFields(lines[1:end]),
	}
	p.doc.Frontmatter = fm
	for i := 0; i <= end; i++ {
		p.doc.kinds[i] = LineFrontmatter
	}
	p.fmEnd = end + 1
}

func parseFrontmatterFields(raw []string) map[string]string {
	fields := map[string]string{}
	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(strings.Join(raw, "\n")), &parsed); err == nil && parsed != nil {
		for k, v := range parsed {
			fields[k] = stringifyYAML(v)
		}
		return fields
	}
	// Malformed YAML still yields the flat key: value pairs so rules can read
	// frontmatter fields; Parse itself stays lenient.
	for _, line := range raw {
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return fields
}

func stringifyYAML(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		if b, err := yaml.Marshal(t); err == nil {
			return strings.TrimSpace(string(b))
		}
		return fmt.Sprint(t)
	}
}

// scanFences finds fenced code blocks from the raw lines, before any markdown
// parsing, so fence state does not depend on the AST. Blockquote prefixes are
// tolerated; indented (four-space) code blocks stay for the AST walk.
func (p *parserCtx) scanFences() {
	lines := p.doc.lines
	var (
		openChar byte
		minLen   int
		openLine int
		info     string
		inFence  bool
		content  []string
	)
	flush := func(endLine int) {
		lang := ""
		if fields := strings.Fields(info); len(fields) > 0 {
			lang = fields[0]
		}
		p.doc.Fences = append(p.doc.Fences, Fence{
			Line:    openLine,
			EndLine: endLine,
			Lang:    lang,
			Info:    info,
			Content: strings.Join(content, "\n"),
		})
		p.fenceByLine[openLine] = true
	}
	for i := p.fmEnd; i < len(lines); i++ {
		raw := lines[i]
		lineNo := i + 1
		stripped := stripBlockquotePrefix(raw)
		if !inFence {
			m := fenceOpenRe.FindStringSubmatch(stripped)
			if m == nil {
				continue
			}
			// CommonMark: a backtick fence's info string may not contain a
			// backtick, otherwise the line is inline code in a paragraph.
			if m[1][0] == '`' && strings.Contains(m[2], "`") {
				continue
			}
			openChar = m[1][0]
			minLen = len(m[1])
			openLine = lineNo
			info = strings.TrimSpace(m[2])
			inFence = true
			content = content[:0]
			p.doc.kinds[i] = LineFence
			continue
		}
		if isFenceClose(stripped, openChar, minLen) {
			p.doc.kinds[i] = LineFence
			flush(lineNo)
			inFence = false
			continue
		}
		p.doc.kinds[i] = LineCode
		content = append(content, raw)
	}
	if inFence {
		flush(len(lines))
	}
}

func stripBlockquotePrefix(s string) string {
	for {
		t := strings.TrimLeft(s, " ")
		if len(s)-len(t) > 3 || !strings.HasPrefix(t, ">") {
			return s
		}
		t = t[1:]
		if strings.HasPrefix(t, " ") {
			t = t[1:]
		}
		s = t
	}
}

func isFenceClose(s string, ch byte, min int) bool {
	t := strings.TrimLeft(s, " ")
	if len(s)-len(t) > 3 {
		return false
	}
	count := 0
	for count < len(t) && t[count] == ch {
		count++
	}
	if count < min {
		return false
	}
	return strings.TrimSpace(t[count:]) == ""
}

func (p *parserCtx) parseBody() {
	lines := p.doc.lines
	if p.fmEnd >= len(lines) {
		return
	}
	p.body = []byte(strings.Join(lines[p.fmEnd:], "\n"))
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	root := md.Parser().Parse(text.NewReader(p.body))
	p.walkChildren(root, walkState{})
}

// walkState carries the ambient context needed by descendants.
type walkState struct {
	blockLine int
}

func (p *parserCtx) walkChildren(parent ast.Node, st walkState) {
	for c := parent.FirstChild(); c != nil; c = c.NextSibling() {
		p.visit(c, st)
	}
}

func (p *parserCtx) visit(n ast.Node, st walkState) {
	switch node := n.(type) {
	case *ast.Heading:
		line := p.startLine(node, st.blockLine)
		text := strings.TrimSpace(p.inlineText(node))
		raw := p.rawLine(line)
		p.doc.Headings = append(p.doc.Headings, Heading{Level: node.Level, Text: text, Raw: raw, Line: line})
		p.setKind(line, LineHeading)
		p.collectInline(node, line)
	case *ast.FencedCodeBlock:
		// Fenced blocks were already recorded from the raw scan; the opening
		// fence is one line above the first content line.
		contentLine := p.firstContentLine(node)
		openLine := contentLine - 1
		if contentLine > 1 && !p.fenceByLine[openLine] {
			// A fence the raw scan missed (for example inside a container the
			// scan does not model): record its content as best we can.
			lang := ""
			if l := node.Language(p.body); len(l) > 0 {
				lang = string(l)
			}
			p.doc.Fences = append(p.doc.Fences, Fence{
				Line:    openLine,
				EndLine: p.endLine(node, contentLine) + 1,
				Lang:    lang,
				Content: string(node.Lines().Value(p.body)),
			})
		}
	case *ast.CodeBlock:
		p.visitCodeBlock(node, st)
	case *ast.Blockquote:
		p.visitBlockquote(node, st)
	case *ast.List:
		p.walkChildren(node, st)
	case *ast.ListItem:
		p.visitListItem(node, st)
	case *ast.Paragraph:
		line := p.startLine(node, st.blockLine)
		p.collectInline(node, line)
		p.walkChildren(node, st)
	case *ast.TextBlock:
		line := p.startLine(node, st.blockLine)
		p.collectInline(node, line)
	case *ast.HTMLBlock:
		start, end, ok := p.nodeSpan(node)
		if ok {
			line, endLine := p.lineOf(start), p.lineOf(end-1)
			for i := line; i <= endLine; i++ {
				if k := p.kindOf(i); k == LineBlank || k == LineProse {
					p.setKind(i, LineHTML)
				}
			}
		}
	case *east.Table:
		p.visitTable(node, st)
	default:
		p.walkChildren(n, st)
	}
}

func (p *parserCtx) visitCodeBlock(node *ast.CodeBlock, st walkState) {
	start, end, ok := p.nodeSpan(node)
	if !ok {
		return
	}
	line := p.lineOf(start)
	endLine := p.lineOf(end - 1)
	body := ""
	if line >= 1 && endLine <= len(p.doc.lines) && line <= endLine {
		body = strings.Join(p.doc.lines[line-1:endLine], "\n")
	}
	p.doc.Fences = append(p.doc.Fences, Fence{
		Line:     line,
		EndLine:  endLine,
		Indented: true,
		Content:  body,
	})
	for i := line; i <= endLine; i++ {
		p.setKind(i, LineCode)
	}
}

func (p *parserCtx) visitBlockquote(node *ast.Blockquote, st walkState) {
	start, end, ok := p.nodeSpan(node)
	if ok {
		line, endLine := p.lineOf(start), p.lineOf(end-1)
		for i := line; i <= endLine; i++ {
			if k := p.kindOf(i); k == LineBlank || k == LineProse {
				p.setKind(i, LineBlockquote)
			}
		}
	}
	p.walkChildren(node, st)
}

func (p *parserCtx) visitListItem(node *ast.ListItem, st walkState) {
	start, end, ok := p.nodeSpan(node)
	if !ok {
		return
	}
	line := p.lineOf(start)
	endLine := p.lineOf(end - 1)
	if endLine > p.doc.NumLines {
		endLine = p.doc.NumLines
	}
	if line < 1 || line > p.doc.NumLines {
		return
	}
	raw := p.doc.lines[line-1]
	var (
		indent int
		marker string
		text   string
	)
	if m := bulletLineRe.FindStringSubmatch(raw); m != nil {
		indent = len(m[1])
		marker = m[2]
		text = m[3]
	} else {
		lead := len(raw) - len(strings.TrimLeft(raw, " \t"))
		indent = lead
		text = strings.TrimSpace(raw)
		if parent, ok := node.Parent().(*ast.List); ok {
			marker = string(parent.Marker)
			if parent.IsOrdered() {
				marker = strconv.Itoa(parent.Start)
				if marker == "0" {
					marker = "1"
				}
				marker += string(parent.Marker)
			}
		}
	}
	name := ""
	if m := inlineCodeRe.FindStringSubmatch(text); m != nil {
		name = m[1]
	}
	depth := 0
	parentLine := 0
	for a := node.Parent(); a != nil; a = a.Parent() {
		if li, ok := a.(*ast.ListItem); ok {
			if parentLine == 0 {
				if s, _, ok := p.nodeSpan(li); ok {
					parentLine = p.lineOf(s)
				}
			}
			depth++
		}
	}
	body := strings.Join(p.doc.lines[line-1:endLine], "\n")
	p.doc.Bullets = append(p.doc.Bullets, Bullet{
		Line:       line,
		EndLine:    endLine,
		Indent:     indent,
		Marker:     marker,
		Depth:      depth,
		ParentLine: parentLine,
		Name:       name,
		Text:       text,
		Body:       body,
	})
	p.setKind(line, LineList)
	p.walkChildren(node, walkState{blockLine: line})
}

func (p *parserCtx) visitTable(tbl *east.Table, _ walkState) {
	start, end, ok := p.nodeSpan(tbl)
	if !ok {
		return
	}
	line := p.lineOf(start)
	endLine := p.lineOf(end - 1)
	var header []string
	var rows [][]string
	for c := tbl.FirstChild(); c != nil; c = c.NextSibling() {
		switch row := c.(type) {
		case *east.TableHeader:
			header = p.tableRow(row)
		case *east.TableRow:
			rows = append(rows, p.tableRow(row))
		}
	}
	if header == nil {
		header = []string{}
	}
	if rows == nil {
		rows = [][]string{}
	}
	p.doc.Tables = append(p.doc.Tables, Table{Line: line, EndLine: endLine, Header: header, Rows: rows})
	for i := line; i <= endLine; i++ {
		p.setKind(i, LineTable)
	}
	p.collectInline(tbl, line)
}

func (p *parserCtx) tableRow(n ast.Node) []string {
	cells := []string{}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if _, ok := c.(*east.TableCell); ok {
			cells = append(cells, strings.TrimSpace(p.inlineText(c)))
		}
	}
	return cells
}

func (p *parserCtx) collectInline(parent ast.Node, fallbackLine int) {
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		switch v := n.(type) {
		case *ast.CodeSpan:
			txt := strings.ReplaceAll(p.inlineText(v), "\n", " ")
			p.doc.InlineCodes = append(p.doc.InlineCodes, InlineCode{
				Line: p.descendantLine(v, fallbackLine),
				Text: txt,
			})
			return
		case *ast.Link:
			p.doc.Links = append(p.doc.Links, LinkRef{
				Line:   p.descendantLine(v, fallbackLine),
				Target: string(v.Destination),
				Text:   p.inlineText(v),
			})
			for c := v.FirstChild(); c != nil; c = c.NextSibling() {
				walk(c)
			}
			return
		case *ast.Image:
			p.doc.Links = append(p.doc.Links, LinkRef{
				Line:   p.descendantLine(v, fallbackLine),
				Target: string(v.Destination),
				Text:   p.inlineText(v),
				Image:  true,
			})
			for c := v.FirstChild(); c != nil; c = c.NextSibling() {
				walk(c)
			}
			return
		case *ast.AutoLink:
			p.doc.Links = append(p.doc.Links, LinkRef{
				Line:   p.descendantLine(v, fallbackLine),
				Target: string(v.URL(p.body)),
				Text:   string(v.Label(p.body)),
			})
			return
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			walk(c)
		}
	}
	walk(parent)
}

// inlineText renders the textual content of n's inline descendants.
func (p *parserCtx) inlineText(n ast.Node) string {
	var b strings.Builder
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch v := c.(type) {
		case *ast.Text:
			b.Write(v.Value(p.body))
			if v.SoftLineBreak() {
				b.WriteByte(' ')
			}
			if v.HardLineBreak() {
				b.WriteByte('\n')
			}
		case *ast.String:
			b.Write(v.Value)
		case *ast.AutoLink:
			b.Write(v.Label(p.body))
		case *ast.CodeSpan:
			b.WriteString(strings.ReplaceAll(p.inlineText(v), "\n", " "))
		case *ast.RawHTML:
			// Raw HTML tags are not text; children carry nothing.
		default:
			b.WriteString(p.inlineText(v))
		}
	}
	return b.String()
}

// scanNotes records NOTE/WARNING/DEPRECATED callouts on non-code lines.
func (p *parserCtx) scanNotes() {
	for n := 1; n <= p.doc.NumLines; n++ {
		k := p.doc.kinds[n-1]
		if k == LineFrontmatter || k == LineFence || k == LineCode {
			continue
		}
		raw := p.doc.lines[n-1]
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if m := noteMarkerRe.FindStringSubmatch(raw); m != nil {
			p.doc.Notes = append(p.doc.Notes, Note{
				Line:     n,
				Marker:   m[1],
				Kind:     strings.ToLower(m[2]),
				Style:    "marker",
				Standard: true,
				Raw:      raw,
			})
			continue
		}
		trimmed := strings.TrimSpace(raw)
		style := ""
		marker := ""
		switch {
		case strings.HasPrefix(trimmed, ">"):
			style = "blockquote"
			marker = ">"
		case noteStrongRe.MatchString(raw):
			style = "strong"
		case noteCodeRe.MatchString(raw):
			style = "codespan"
		default:
			continue
		}
		kind := ""
		if m := noteStrongRe.FindStringSubmatch(raw); m != nil {
			kind = strings.ToLower(m[1])
		} else if m := noteCodeRe.FindStringSubmatch(raw); m != nil {
			kind = strings.ToLower(m[1])
		} else if m := noteArrowKind.FindStringSubmatch(raw); m != nil {
			kind = strings.ToLower(m[1])
		}
		if kind == "" {
			continue
		}
		p.doc.Notes = append(p.doc.Notes, Note{
			Line:   n,
			Marker: marker,
			Kind:   kind,
			Style:  style,
			Raw:    raw,
		})
	}
}

func (d *Doc) buildSections() {
	root := &Section{Level: 0, Line: 1, EndLine: d.NumLines}
	d.root = root
	stack := []*Section{root}
	flat := make([]*Section, 0, len(d.Headings))
	for _, h := range d.Headings {
		for len(stack) > 1 && stack[len(stack)-1].Level >= h.Level {
			stack = stack[:len(stack)-1]
		}
		parent := stack[len(stack)-1]
		sec := &Section{Level: h.Level, Title: h.Text, Line: h.Line, EndLine: d.NumLines, Parent: parent}
		parent.Children = append(parent.Children, sec)
		stack = append(stack, sec)
		flat = append(flat, sec)
	}
	for i, sec := range flat {
		for j := i + 1; j < len(d.Headings); j++ {
			if d.Headings[j].Level <= sec.Level {
				sec.EndLine = d.Headings[j].Line - 1
				break
			}
		}
		if sec.EndLine < sec.Line {
			sec.EndLine = sec.Line
		}
	}
	d.Sections = root.Children
	if d.Sections == nil {
		d.Sections = []*Section{}
	}
	for _, h := range d.Headings {
		if h.Level == 1 {
			d.Title = h.Text
			d.TitleLine = h.Line
			break
		}
	}
	if d.Title == "" && len(d.Headings) > 0 && d.Headings[0].Level > 1 {
		d.Title = d.Headings[0].Text
		d.TitleLine = d.Headings[0].Line
	}
}

func (d *Doc) backfillBullets() {
	for i := range d.Bullets {
		b := &d.Bullets[i]
		for sec := d.SectionAt(b.Line); sec != nil; sec = sec.Parent {
			if sec.Level >= 3 && b.Block == "" {
				b.Block = sec.Title
			}
			if sec.Level == 2 && b.Section == "" {
				b.Section = sec.Title
			}
		}
	}
}

func (p *parserCtx) kindOf(line int) LineKind {
	if line < 1 || line > len(p.doc.kinds) {
		return LineProse
	}
	return p.doc.kinds[line-1]
}

// setKind updates the kind of line unless it is locked to a code/frontmatter
// region or already a heading/table.
func (p *parserCtx) setKind(line int, k LineKind) {
	if line < 1 || line > len(p.doc.kinds) {
		return
	}
	cur := p.doc.kinds[line-1]
	if cur == LineFrontmatter || cur == LineFence || cur == LineCode {
		return
	}
	if cur == LineHeading || cur == LineTable || cur == LineList {
		return
	}
	p.doc.kinds[line-1] = k
}

func (p *parserCtx) rawLine(line int) string {
	if line < 1 || line > len(p.doc.lines) {
		return ""
	}
	return p.doc.lines[line-1]
}

// lineOf maps a byte offset in p.body to a 1-based document line.
func (p *parserCtx) lineOf(off int) int {
	if off < 0 {
		off = 0
	}
	if off > len(p.body) {
		off = len(p.body)
	}
	line := p.fmEnd + bytes.Count(p.body[:off], []byte("\n")) + 1
	if n := p.doc.NumLines; n > 0 && line > n {
		return n
	}
	return line
}

func nodeLines(n ast.Node) *text.Segments {
	// Lines() panics on inline nodes, so gate on the node type first.
	if n.Type() != ast.TypeBlock {
		return nil
	}
	return n.Lines()
}

// nodeSpan returns the byte range covered by n's block lines and text
// segments.
func (p *parserCtx) nodeSpan(n ast.Node) (start, end int, ok bool) {
	start, end = -1, -1
	cover := func(s, e int) {
		if s < 0 || e < s {
			return
		}
		if start == -1 || s < start {
			start = s
		}
		if e > end {
			end = e
		}
	}
	var walk func(ast.Node)
	walk = func(x ast.Node) {
		if segs := nodeLines(x); segs != nil && segs.Len() > 0 {
			for i := 0; i < segs.Len(); i++ {
				seg := segs.At(i)
				cover(seg.Start, seg.Stop)
			}
		}
		if t, ok := x.(*ast.Text); ok {
			cover(t.Segment.Start, t.Segment.Stop)
		}
		for c := x.FirstChild(); c != nil; c = c.NextSibling() {
			walk(c)
		}
	}
	walk(n)
	if start < 0 || end <= start {
		return 0, 0, false
	}
	return start, end, true
}

func (p *parserCtx) startLine(n ast.Node, fallback int) int {
	if start, _, ok := p.nodeSpan(n); ok {
		return p.lineOf(start)
	}
	if fallback < 1 {
		fallback = 1
	}
	return fallback
}

func (p *parserCtx) endLine(n ast.Node, fallback int) int {
	if _, end, ok := p.nodeSpan(n); ok && end > 0 {
		return p.lineOf(end - 1)
	}
	return fallback
}

// firstContentLine is the first line of a fenced block's content; the opening
// fence is the line before it.
func (p *parserCtx) firstContentLine(n ast.Node) int {
	start, _, ok := p.nodeSpan(n)
	if !ok {
		return 0
	}
	return p.lineOf(start)
}

// descendantLine locates the line of the first text segment below n, falling
// back to fallback when the node carries no position (for example AutoLink).
func (p *parserCtx) descendantLine(n ast.Node, fallback int) int {
	min := -1
	var walk func(ast.Node)
	walk = func(x ast.Node) {
		if t, ok := x.(*ast.Text); ok && t.Segment.Start >= 0 {
			if min == -1 || t.Segment.Start < min {
				min = t.Segment.Start
			}
		}
		for c := x.FirstChild(); c != nil; c = c.NextSibling() {
			walk(c)
		}
	}
	walk(n)
	if min >= 0 {
		return p.lineOf(min)
	}
	if fallback < 1 {
		fallback = 1
	}
	return fallback
}
