// Package docmodel turns provider documentation pages into a stable,
// AST-backed model. Rules inspect this model instead of re-implementing
// markdown scanning; every model node keeps the source line it came from so
// diagnostics stay pin-pointable.
//
// The model intentionally keeps the raw lines and a per-line kind index next
// to the structured nodes: legacy checks are line-oriented, and a rules
// migration must be able to reproduce their verdicts without re-parsing the
// file.
package docmodel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// LineKind tells what a source line belongs to. It is derived once at parse
// time so rules can cheaply ask "is this line inside a fence?".
type LineKind string

const (
	LineBlank       LineKind = "blank"
	LineFrontmatter LineKind = "frontmatter"
	LineHeading     LineKind = "heading"
	LineFence       LineKind = "fence"
	LineCode        LineKind = "code"
	LineTable       LineKind = "table"
	LineList        LineKind = "list"
	LineBlockquote  LineKind = "blockquote"
	LineHTML        LineKind = "html"
	LineProse       LineKind = "prose"
)

// Doc is the parsed representation of one documentation page.
type Doc struct {
	Path        string       `json:"path"`
	NumLines    int          `json:"num_lines"`
	Frontmatter *Frontmatter `json:"frontmatter,omitempty"`

	Title     string `json:"title,omitempty"`
	TitleLine int    `json:"title_line,omitempty"`

	// Sections is the heading tree; Headings keeps the same headings in
	// document order for rules that only need levels and titles.
	Sections []*Section `json:"sections"`
	Headings []Heading  `json:"headings"`

	Bullets     []Bullet     `json:"bullets"`
	Notes       []Note       `json:"notes"`
	Fences      []Fence      `json:"fences"`
	Tables      []Table      `json:"tables"`
	Links       []LinkRef    `json:"links"`
	InlineCodes []InlineCode `json:"inline_codes"`

	lines  []string
	kinds  []LineKind
	root   *Section
	hasSrc bool
}

// Frontmatter is the YAML block delimited by --- ... --- at the top of the
// page, if present.
type Frontmatter struct {
	StartLine int               `json:"start_line"`
	EndLine   int               `json:"end_line"`
	Fields    map[string]string `json:"fields"`
	Raw       string            `json:"raw"`
}

// Heading is one markdown heading in document order.
type Heading struct {
	Level int    `json:"level"`
	Text  string `json:"text"`
	Raw   string `json:"raw"`
	Line  int    `json:"line"`
}

// Section is one heading and the source range it owns.
type Section struct {
	Level    int        `json:"level"`
	Title    string     `json:"title"`
	Line     int        `json:"line"`
	EndLine  int        `json:"end_line"`
	Parent   *Section   `json:"-"`
	Children []*Section `json:"children,omitempty"`
}

// Bullet is one markdown list item. The first-line shape is what provider
// docs use for argument entries: `* \`name\` - (Optional, String) ...`.
type Bullet struct {
	Line       int    `json:"line"`
	EndLine    int    `json:"end_line"`
	Indent     int    `json:"indent"`
	Marker     string `json:"marker"`
	Depth      int    `json:"depth"`
	ParentLine int    `json:"parent_line,omitempty"`
	// Name is the first inline-code token of the item text, when present.
	Name string `json:"name,omitempty"`
	// Text is the first source line after the list marker.
	Text string `json:"text"`
	// Body is the raw source of the whole item, continuation lines included.
	Body string `json:"body"`
	// Section is the nearest level-2 section title, Block the nearest
	// subsection (### or deeper) title, if any.
	Section string `json:"section,omitempty"`
	Block   string `json:"block,omitempty"`
}

// Note is a NOTE/WARNING marker found on a non-code line. Style records how
// it is written so a rule can distinguish the standard callout from prose
// variants.
type Note struct {
	Line     int    `json:"line"`
	Marker   string `json:"marker,omitempty"` // "->" or "~>"
	Kind     string `json:"kind"`             // "note" or "warning"
	Style    string `json:"style"`            // "marker", "strong", "codespan", "blockquote"
	Standard bool   `json:"standard"`
	Raw      string `json:"raw"`
}

// Fence is a fenced (or indented) code block.
type Fence struct {
	Line     int    `json:"line"`
	EndLine  int    `json:"end_line"`
	Lang     string `json:"lang"`
	Info     string `json:"info,omitempty"`
	Indented bool   `json:"indented,omitempty"`
	Content  string `json:"content"`
}

// Table is a GFM table.
type Table struct {
	Line    int        `json:"line"`
	EndLine int        `json:"end_line"`
	Header  []string   `json:"header"`
	Rows    [][]string `json:"rows"`
}

// LinkRef is one link or image destination.
type LinkRef struct {
	Line   int    `json:"line"`
	Target string `json:"target"`
	Text   string `json:"text,omitempty"`
	Image  bool   `json:"image,omitempty"`
}

// InlineCode is one inline code span outside code blocks.
type InlineCode struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

// NumLinesOf returns the line count of src as split by Parse: a trailing
// newline does not create an extra empty line.
func NumLinesOf(src []byte) int {
	return len(splitLines(string(src)))
}

// Line returns the 1-based source line n, or "" when out of range.
func (d *Doc) Line(n int) string {
	if n < 1 || n > len(d.lines) {
		return ""
	}
	return d.lines[n-1]
}

// Lines returns the source lines, index 0 being line 1. The slice is read
// only; callers must not modify it.
func (d *Doc) Lines() []string { return d.lines }

// Kind returns the line kind of line n, or LineProse when out of range.
func (d *Doc) Kind(n int) LineKind {
	if n < 1 || n > len(d.kinds) {
		return LineProse
	}
	return d.kinds[n-1]
}

// InFence reports whether line n belongs to a code block.
func (d *Doc) InFence(n int) bool {
	k := d.Kind(n)
	return k == LineFence || k == LineCode
}

// FrontmatterEnd is the last line of the frontmatter, or 0 when absent.
func (d *Doc) FrontmatterEnd() int {
	if d.Frontmatter == nil {
		return 0
	}
	return d.Frontmatter.EndLine
}

// SectionAt returns the innermost section containing line n. When the line
// sits before the first heading, the document root (Level 0) is returned.
func (d *Doc) SectionAt(n int) *Section {
	if d.root == nil {
		return nil
	}
	cur := d.root
	for {
		next := (*Section)(nil)
		for _, c := range cur.Children {
			if c.Line <= n && n <= c.EndLine {
				next = c
				break
			}
			if c.Line > n {
				break
			}
		}
		if next == nil {
			return cur
		}
		cur = next
	}
}

// FindSections returns every section whose title equals title exactly.
func (d *Doc) FindSections(title string) []*Section {
	var out []*Section
	var walk func(*Section)
	walk = func(s *Section) {
		for _, c := range s.Children {
			if c.Title == title {
				out = append(out, c)
			}
			walk(c)
		}
	}
	if d.root != nil {
		walk(d.root)
	}
	return out
}

// Marshal returns the deterministic JSON encoding of the model (source lines
// excluded). It is the input to golden comparisons.
func Marshal(d *Doc) ([]byte, error) {
	return json.Marshal(d)
}

// Fingerprint is the hex sha256 of Marshal(d).
func Fingerprint(d *Doc) (string, error) {
	b, err := Marshal(d)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
