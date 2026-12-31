package docmodel

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateGolden = flag.Bool("update", false, "rewrite testdata golden files")

func TestParseGolden(t *testing.T) {
	src, err := os.ReadFile("testdata/sample.markdown")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Parse("testdata/sample.markdown", src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	pretty, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent: %v", err)
	}
	pretty = append(pretty, '\n')

	goldenPath := "testdata/sample.golden.json"
	if *updateGolden {
		if err := os.WriteFile(goldenPath, pretty, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pretty, want) {
		t.Errorf("model golden mismatch for testdata/sample.markdown; refresh with: go test ./scripts/doccheck/docmodel -run TestParseGolden -update")
	}

	compact, err := Marshal(doc)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	sum := sha256.Sum256(compact)
	fp, err := Fingerprint(doc)
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}
	if fp != hex.EncodeToString(sum[:]) {
		t.Errorf("Fingerprint = %s, want sha256(Marshal) = %s", fp, hex.EncodeToString(sum[:]))
	}
}

func TestParseNumLines(t *testing.T) {
	cases := []struct {
		src  string
		want int
	}{
		{"", 0},
		{"a", 1},
		{"a\n", 1},
		{"a\nb\n", 2},
		{"a\r\nb\r\n", 2},
		{"a\r\nb", 2},
		{"a\n\n", 2},
	}
	for _, c := range cases {
		if got := NumLinesOf([]byte(c.src)); got != c.want {
			t.Errorf("NumLinesOf(%q) = %d, want %d", c.src, got, c.want)
		}
	}
}

func TestParseFrontmatter(t *testing.T) {
	doc, err := Parse("x.markdown", []byte("---\nsubcategory: \"VPC\"\nlayout: alicloud\ndescription: |-\n  line one\n  line two\n---\n\n# title\n"))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Frontmatter == nil {
		t.Fatal("Frontmatter is nil")
	}
	if doc.Frontmatter.StartLine != 1 || doc.Frontmatter.EndLine != 7 {
		t.Errorf("frontmatter lines = %d..%d, want 1..7", doc.Frontmatter.StartLine, doc.Frontmatter.EndLine)
	}
	if got := doc.Frontmatter.Fields["subcategory"]; got != "VPC" {
		t.Errorf("subcategory = %q, want VPC", got)
	}
	if got := doc.Frontmatter.Fields["description"]; got != "line one\nline two" {
		t.Errorf("description = %q", got)
	}
	if doc.FrontmatterEnd() != 7 {
		t.Errorf("FrontmatterEnd = %d, want 7", doc.FrontmatterEnd())
	}
	if got := doc.Kind(1); got != LineFrontmatter {
		t.Errorf("Kind(1) = %q, want frontmatter", got)
	}
	if doc.Title != "title" || doc.TitleLine != 9 {
		t.Errorf("title = %q at %d, want title at 9", doc.Title, doc.TitleLine)
	}

	noFM, err := Parse("y.markdown", []byte("# only title\n"))
	if err != nil {
		t.Fatal(err)
	}
	if noFM.Frontmatter != nil || noFM.FrontmatterEnd() != 0 {
		t.Errorf("expected no frontmatter, got %+v", noFM.Frontmatter)
	}

	unclosed, err := Parse("z.markdown", []byte("---\nnot: closed\n\n# title\n"))
	if err != nil {
		t.Fatal(err)
	}
	if unclosed.Frontmatter != nil {
		t.Errorf("unclosed --- must not parse as frontmatter, got %+v", unclosed.Frontmatter)
	}
}

func TestParseNotesAndFences(t *testing.T) {
	src := strings.Join([]string{
		"# demo",
		"",
		"-> **NOTE:** available since v1.0.0.",
		"",
		"~> **WARNING:** handle with care.",
		"",
		"**NOTE:** strong style callout.",
		"",
		"`WARNING`: codespan style callout.",
		"",
		"```text",
		"-> **NOTE:** inside a fence.",
		"plain code line",
		"```",
		"",
		"> **NOTE:** blockquote callout.",
		"",
		"    indented code line",
		"",
	}, "\n")
	doc, err := Parse("notes.markdown", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Notes) != 5 {
		t.Fatalf("len(Notes) = %d, want 5: %+v", len(doc.Notes), doc.Notes)
	}
	wantNotes := []struct {
		line     int
		kind     string
		style    string
		standard bool
	}{
		{3, "note", "marker", true},
		{5, "warning", "marker", true},
		{7, "note", "strong", false},
		{9, "warning", "codespan", false},
		{16, "note", "blockquote", false},
	}
	for i, w := range wantNotes {
		n := doc.Notes[i]
		if n.Line != w.line || n.Kind != w.kind || n.Style != w.style || n.Standard != w.standard {
			t.Errorf("Note[%d] = %+v, want line=%d kind=%s style=%s standard=%t", i, n, w.line, w.kind, w.style, w.standard)
		}
	}
	for _, n := range doc.Notes {
		if n.Line == 12 {
			t.Errorf("note inside fence was reported: %+v", n)
		}
	}

	if len(doc.Fences) != 2 {
		t.Fatalf("len(Fences) = %d, want 2: %+v", len(doc.Fences), doc.Fences)
	}
	f := doc.Fences[0]
	if f.Line != 11 || f.EndLine != 14 || f.Lang != "text" || f.Indented {
		t.Errorf("fenced block = %+v", f)
	}
	if !strings.Contains(f.Content, "inside a fence") {
		t.Errorf("fence content missing code line: %q", f.Content)
	}
	for _, line := range []int{11, 14} {
		if got := doc.Kind(line); got != LineFence {
			t.Errorf("Kind(%d) = %q, want fence", line, got)
		}
	}
	for _, line := range []int{12, 13} {
		if got := doc.Kind(line); got != LineCode {
			t.Errorf("Kind(%d) = %q, want code", line, got)
		}
		if !doc.InFence(line) {
			t.Errorf("InFence(%d) = false, want true", line)
		}
	}
	if doc.InFence(3) {
		t.Error("InFence(3) = true for prose line")
	}
	ind := doc.Fences[1]
	if ind.Line != 18 || ind.EndLine != 18 || !ind.Indented {
		t.Errorf("indented code block = %+v", ind)
	}
	if got := doc.Kind(18); got != LineCode {
		t.Errorf("Kind(18) = %q, want code", got)
	}
}

func TestParseBullets(t *testing.T) {
	src := strings.Join([]string{
		"# demo",
		"",
		"## Argument Reference",
		"",
		"* `outer` - (Required, String) Outer attribute.",
		"  continuation line.",
		"  * `inner` - (Optional, List) Inner attribute.",
		"* `sibling` - (Optional, Map) Sibling.",
		"",
		"### `block`",
		"",
		"* `leaf` - (Optional, String) Leaf attribute.",
		"- `dash` - (Optional, String) Dash bullet.",
		"",
	}, "\n")
	doc, err := Parse("bullets.markdown", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Bullets) != 5 {
		t.Fatalf("len(Bullets) = %d, want 5: %+v", len(doc.Bullets), doc.Bullets)
	}
	byName := map[string]Bullet{}
	for _, b := range doc.Bullets {
		byName[b.Name] = b
	}
	for _, name := range []string{"outer", "inner", "sibling", "leaf", "dash"} {
		if _, ok := byName[name]; !ok {
			t.Fatalf("bullet %q not found in %+v", name, doc.Bullets)
		}
	}

	outer := byName["outer"]
	if outer.Line != 5 || outer.Depth != 0 || outer.Marker != "*" || outer.ParentLine != 0 {
		t.Errorf("outer = %+v", outer)
	}
	if outer.Section != "Argument Reference" || outer.Block != "" {
		t.Errorf("outer section/block = %q/%q", outer.Section, outer.Block)
	}
	if outer.EndLine != 7 {
		t.Errorf("outer EndLine = %d, want 7 (includes nested item)", outer.EndLine)
	}
	if !strings.Contains(outer.Body, "continuation line.") || !strings.Contains(outer.Body, "`inner`") {
		t.Errorf("outer Body = %q", outer.Body)
	}

	inner := byName["inner"]
	if inner.Line != 7 || inner.Depth != 1 || inner.ParentLine != 5 || inner.Indent != 2 {
		t.Errorf("inner = %+v", inner)
	}
	if inner.Section != "Argument Reference" || inner.Block != "" {
		t.Errorf("inner section/block = %q/%q", inner.Section, inner.Block)
	}

	sibling := byName["sibling"]
	if sibling.Line != 8 || sibling.Depth != 0 || sibling.ParentLine != 0 {
		t.Errorf("sibling = %+v", sibling)
	}

	leaf := byName["leaf"]
	if leaf.Line != 12 || leaf.Section != "Argument Reference" || leaf.Block != "block" {
		t.Errorf("leaf = %+v", leaf)
	}
	if dash := byName["dash"]; dash.Marker != "-" || dash.Line != 13 {
		t.Errorf("dash = %+v", dash)
	}
	if got := doc.Kind(5); got != LineList {
		t.Errorf("Kind(5) = %q, want list", got)
	}
}

func TestParseTableAndLinks(t *testing.T) {
	src := strings.Join([]string{
		"# demo",
		"",
		"| Name | Meaning |",
		"|------|---------|",
		"| `create` | Defaults to `5m`. |",
		"| delete | Removes the thing. |",
		"",
		"See [docs](https://example.com/docs), <https://example.com/auto>, ![img](https://example.com/a.png).",
		"",
	}, "\n")
	doc, err := Parse("table.markdown", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Tables) != 1 {
		t.Fatalf("len(Tables) = %d, want 1", len(doc.Tables))
	}
	tbl := doc.Tables[0]
	if tbl.Line != 3 || tbl.EndLine != 6 {
		t.Errorf("table lines = %d..%d, want 3..6", tbl.Line, tbl.EndLine)
	}
	if len(tbl.Header) != 2 || tbl.Header[0] != "Name" || tbl.Header[1] != "Meaning" {
		t.Errorf("table header = %v", tbl.Header)
	}
	if len(tbl.Rows) != 2 {
		t.Fatalf("table rows = %v", tbl.Rows)
	}
	if tbl.Rows[0][0] != "create" || tbl.Rows[0][1] != "Defaults to 5m." {
		t.Errorf("row 0 = %v", tbl.Rows[0])
	}
	if tbl.Rows[1][0] != "delete" || tbl.Rows[1][1] != "Removes the thing." {
		t.Errorf("row 1 = %v", tbl.Rows[1])
	}
	if got := doc.Kind(4); got != LineTable {
		t.Errorf("Kind(4) = %q, want table", got)
	}

	var targets []string
	var images []bool
	for _, l := range doc.Links {
		targets = append(targets, l.Target)
		images = append(images, l.Image)
		if l.Line != 8 {
			t.Errorf("link %q line = %d, want 8", l.Target, l.Line)
		}
	}
	wantTargets := []string{"https://example.com/docs", "https://example.com/auto", "https://example.com/a.png"}
	if strings.Join(targets, ",") != strings.Join(wantTargets, ",") {
		t.Errorf("link targets = %v, want %v", targets, wantTargets)
	}
	if len(images) != 3 || images[2] != true || images[1] != false {
		t.Errorf("link image flags = %v", images)
	}
}

func TestParseSections(t *testing.T) {
	src := strings.Join([]string{
		"# Title",
		"intro",
		"## A",
		"a text",
		"### A1",
		"a1 text",
		"## B",
		"b text",
		"",
	}, "\n")
	doc, err := Parse("sections.markdown", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Sections) != 1 || doc.Sections[0].Title != "Title" || doc.Sections[0].EndLine != 8 {
		t.Fatalf("top sections = %+v", doc.Sections)
	}
	top := doc.Sections[0]
	if len(top.Children) != 2 {
		t.Fatalf("Title children = %+v", top.Children)
	}
	a, b := top.Children[0], top.Children[1]
	if a.Title != "A" || a.Line != 3 || a.EndLine != 6 {
		t.Errorf("A = %+v", a)
	}
	if b.Title != "B" || b.Line != 7 || b.EndLine != 8 {
		t.Errorf("B = %+v", b)
	}
	if len(a.Children) != 1 || a.Children[0].Title != "A1" || a.Children[0].EndLine != 6 {
		t.Errorf("A children = %+v", a.Children)
	}
	want := map[int]string{1: "Title", 2: "Title", 4: "A", 6: "A1", 8: "B"}
	for line, title := range want {
		sec := doc.SectionAt(line)
		if sec == nil || sec.Title != title {
			t.Errorf("SectionAt(%d) = %+v, want %q", line, sec, title)
		}
	}
	if got := doc.FindSections("A1"); len(got) != 1 || got[0].Level != 3 {
		t.Errorf("FindSections(A1) = %+v", got)
	}
	if got := doc.FindSections("Missing"); len(got) != 0 {
		t.Errorf("FindSections(Missing) = %+v", got)
	}
}

func TestDocLineAccessors(t *testing.T) {
	doc, err := Parse("x.markdown", []byte("first\nsecond\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Line(1); got != "first" {
		t.Errorf("Line(1) = %q", got)
	}
	if got := doc.Line(2); got != "second" {
		t.Errorf("Line(2) = %q", got)
	}
	if doc.Line(0) != "" || doc.Line(3) != "" {
		t.Error("out-of-range Line must return empty string")
	}
	if doc.Kind(0) != LineProse || doc.Kind(99) != LineProse {
		t.Error("out-of-range Kind must return LineProse")
	}
	if doc.InFence(0) || doc.InFence(99) {
		t.Error("out-of-range InFence must be false")
	}
	if got := len(doc.Lines()); got != 2 {
		t.Errorf("len(Lines) = %d, want 2", got)
	}
}

func TestParseCorpusSmoke(t *testing.T) {
	root := filepath.Join("..", "..", "..", "website", "docs")
	if _, err := os.Stat(root); err != nil {
		t.Skipf("documentation corpus not present: %v", err)
	}
	files := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".md", ".markdown":
		default:
			return nil
		}
		src, rerr := os.ReadFile(p)
		if rerr != nil {
			t.Errorf("read %s: %v", p, rerr)
			return nil
		}
		doc, perr := Parse(filepath.ToSlash(p), src)
		if perr != nil {
			t.Errorf("parse %s: %v", p, perr)
			return nil
		}
		files++
		if doc.NumLines != len(doc.Lines()) {
			t.Errorf("%s: NumLines=%d len(Lines)=%d", p, doc.NumLines, len(doc.Lines()))
		}
		for _, h := range doc.Headings {
			if h.Line < 1 || h.Line > doc.NumLines {
				t.Errorf("%s: heading %q line %d out of range", p, h.Text, h.Line)
				break
			}
		}
		for _, b := range doc.Bullets {
			if b.Line < 1 || b.EndLine > doc.NumLines || b.EndLine < b.Line {
				t.Errorf("%s: bullet %q range %d..%d out of bounds", p, b.Name, b.Line, b.EndLine)
				break
			}
		}
		for _, n := range doc.Notes {
			if n.Line < 1 || n.Line > doc.NumLines || doc.InFence(n.Line) {
				t.Errorf("%s: note at line %d invalid", p, n.Line)
				break
			}
		}
		for _, f := range doc.Fences {
			if f.Line < 1 || f.EndLine > doc.NumLines || f.EndLine < f.Line {
				t.Errorf("%s: fence range %d..%d out of bounds", p, f.Line, f.EndLine)
				break
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk corpus: %v", err)
	}
	if files == 0 {
		t.Error("no documentation pages found under website/docs")
	}
}
