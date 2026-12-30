package rules

import (
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/docmodel"
)

const docValueDOC = `## Argument Reference

The following arguments are supported:

* ` + "`status`" + ` - (Optional, String) The status of the instance.

* ` + "`instance_name`" + ` - (Optional, String) The name of the instance.

## Attributes Reference
`

// lineContaining returns the 1-based line of the first line containing sub.
func lineContaining(t *testing.T, text, sub string) int {
	t.Helper()
	for i, line := range strings.Split(text, "\n") {
		if strings.Contains(line, sub) {
			return i + 1
		}
	}
	t.Fatalf("no line contains %q", sub)
	return 0
}

func docValueProblems(t *testing.T, path, text string, added []int) []doccheck.Result {
	t.Helper()
	doc, err := docmodel.Parse(path, []byte(text))
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return DocValue{}.Check(&doccheck.Context{
		Doc:    doc,
		Mode:   doccheck.ModeDiff,
		Change: &doccheck.FileChange{Path: path, AddedLines: added},
	})
}

// docValueForAddedBullet runs the diff gate for the bullet line containing sub.
func docValueForAddedBullet(t *testing.T, text, sub string) []doccheck.Result {
	t.Helper()
	return docValueProblems(t, "website/docs/r/page.html.markdown", text, []int{lineContaining(t, text, sub)})
}

func TestDocValueMissingValuesFails(t *testing.T) {
	got := docValueForAddedBullet(t, docValueDOC, "* `status` -")
	if len(got) != 1 {
		t.Fatalf("want 1 finding, got %+v", got)
	}
	if got[0].Line != 5 {
		t.Errorf("line = %d, want 5", got[0].Line)
	}
	if got[0].Severity != doccheck.SeverityError {
		t.Errorf("severity = %q, want error", got[0].Severity)
	}
	wantMsg := "`status` adds no documented value domain, default, example or authoritative reference: (Optional, String) The status of the instance."
	if got[0].Message != wantMsg {
		t.Errorf("message = %q, want %q", got[0].Message, wantMsg)
	}
}

func TestDocValueDocumentedShapesPass(t *testing.T) {
	cases := []struct {
		name        string
		attr        string
		description string
	}{
		{"values", "status", "The status of the instance. Valid values: `Running`, `Stopped`."},
		{"bullet values", "status", "The status of the instance. Valid values:\n  - `Running`: running."},
		{"default", "status", "The status of the instance. Default to `Stopped`."},
		{"reference", "status", "The status of the instance. For details, see [Instance specifications](https://example.com)."},
		{"block pointer", "content", "Configuration Content See [`content`](#content) below."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := strings.Replace(docValueDOC,
				"* `status` - (Optional, String) The status of the instance.",
				"* `"+tc.attr+"` - (Optional, String) "+tc.description, 1)
			got := docValueForAddedBullet(t, doc, "* `")
			if len(got) != 0 {
				t.Fatalf("expected pass, got %+v", got)
			}
		})
	}
}

func TestDocValueSelfEvidentIgnored(t *testing.T) {
	if got := docValueForAddedBullet(t, docValueDOC, "* `instance_name` -"); len(got) != 0 {
		t.Fatalf("self-evident attribute judged, got %+v", got)
	}
}

func TestDocValueStructuredRequiresDetail(t *testing.T) {
	doc := strings.Replace(docValueDOC,
		"* `status` - (Optional, String) The status of the instance.",
		"* `user_data` - (Optional, String) User data.", 1)
	got := docValueForAddedBullet(t, doc, "* `user_data` -")
	if len(got) != 1 {
		t.Fatalf("want 1 finding, got %+v", got)
	}
}

func TestDocValueNestedBlockJudged(t *testing.T) {
	doc := strings.Replace(docValueDOC,
		"* `status` - (Optional, String) The status of the instance.",
		"---\n\n### `targets`\n\nThe `targets` block supports the following:\n\n* `status` - (Optional, String) Nested status.", 1)
	got := docValueForAddedBullet(t, doc, "Nested status.")
	if len(got) != 1 {
		t.Fatalf("want 1 finding for nested block bullet, got %+v", got)
	}
	if want := lineContaining(t, doc, "Nested status."); got[0].Line != want {
		t.Errorf("line = %d, want %d", got[0].Line, want)
	}
}

func TestDocValueNestedBlockDocumentedPasses(t *testing.T) {
	doc := strings.Replace(docValueDOC,
		"* `status` - (Optional, String) The status of the instance.",
		"---\n\n### `targets`\n\n* `status` - (Optional, String) Nested status. Valid values: `Running`, `Stopped`.", 1)
	if got := docValueForAddedBullet(t, doc, "Nested status."); len(got) != 0 {
		t.Fatalf("documented nested block bullet judged, got %+v", got)
	}
}

func TestDocValueDiffUsesBulletOwnDescription(t *testing.T) {
	doc := strings.Join([]string{
		"## Argument Reference",
		"",
		"* `status` - (Optional, String) The status of the instance.",
		"",
		"---",
		"",
		"### `targets`",
		"",
		"* `status` - (Optional, String) The target status. Valid values: `Enabled`, `Disabled`.",
		"",
		"## Attributes Reference",
		"",
	}, "\n")
	if got := docValueForAddedBullet(t, doc, "The target status."); len(got) != 0 {
		t.Fatalf("documented nested bullet judged by a same-named top-level bullet, got %+v", got)
	}
}

func TestDocValueBulletOutsideArgumentSectionIgnored(t *testing.T) {
	doc := docValueDOC + "\n* `status` - The status attribute.\n"
	if got := docValueForAddedBullet(t, doc, "The status attribute."); len(got) != 0 {
		t.Fatalf("attribute bullet judged, got %+v", got)
	}
}

func TestDocValueRemovedOrContextLinesIgnored(t *testing.T) {
	if got := docValueProblems(t, "website/docs/r/page.html.markdown", docValueDOC, nil); len(got) != 0 {
		t.Fatalf("context lines judged, got %+v", got)
	}
	// Line 2 is blank, not an added bullet.
	if got := docValueProblems(t, "website/docs/r/page.html.markdown", docValueDOC, []int{2}); len(got) != 0 {
		t.Fatalf("non-bullet added line judged, got %+v", got)
	}
}

func TestDocValueEmptyDescriptionDoesNotCrash(t *testing.T) {
	doc := strings.Replace(docValueDOC,
		"* `status` - (Optional, String) The status of the instance.",
		"* `config` - ", 1)
	got := docValueForAddedBullet(t, doc, "* `config` -")
	if len(got) != 1 {
		t.Fatalf("want 1 finding, got %+v", got)
	}
	if got[0].Message != "`config` adds no documented value domain, default, example or authoritative reference: " {
		t.Errorf("message = %q", got[0].Message)
	}
}

func TestDocValueLookbehindExcludesDefaultValueColon(t *testing.T) {
	// "xdefault value: y" has no word boundary before default, so DEFAULT does
	// not match, and the VALID colon alternative is excluded by the
	// legacy "(?<!default )" lookbehind.
	doc := strings.Replace(docValueDOC,
		"* `status` - (Optional, String) The status of the instance.",
		"* `status` - (Optional, String) xdefault value: y.", 1)
	if got := docValueForAddedBullet(t, doc, "* `status` -"); len(got) != 1 {
		t.Fatalf("want 1 finding, got %+v", got)
	}
}

func TestDocValueDiffOnlyMarkdownSuffix(t *testing.T) {
	got := docValueProblems(t, "website/docs/r/page.html.md", docValueDOC, []int{5})
	if len(got) != 0 {
		t.Fatalf(".md page judged, got %+v", got)
	}
}

func TestDocValueAllModeAuditsArgumentBullets(t *testing.T) {
	text := strings.Join([]string{
		"## Argument Reference",
		"",
		"* `status` - (Optional, String) The status of the instance.",
		"",
		"* `type` - (Optional, String) The type.",
		"",
		"* `instance_name` - (Optional, String) The name of the instance.",
		"",
		"---",
		"",
		"### `nested`",
		"",
		"* `status` - (Optional, String) Nested status.",
		"",
		"## Attributes Reference",
		"",
		"* `mode` - The mode.",
		"",
	}, "\n")
	doc, err := docmodel.Parse("website/docs/r/page.html.markdown", []byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got := DocValue{}.Check(&doccheck.Context{Doc: doc, Mode: doccheck.ModeAll})
	if len(got) != 3 {
		t.Fatalf("want 3 findings, got %+v", got)
	}
	if got[0].Line != 3 || !strings.Contains(got[0].Message, "`status`") {
		t.Errorf("first finding = %+v, want status at line 3", got[0])
	}
	if got[1].Line != 5 || !strings.Contains(got[1].Message, "`type`") {
		t.Errorf("second finding = %+v, want type at line 5", got[1])
	}
	if got[2].Line != 13 || !strings.Contains(got[2].Message, "`status`") {
		t.Errorf("third finding = %+v, want nested status at line 13", got[2])
	}
}

const docValueTableDOC = `## Argument Reference

The following arguments are supported:

| Key | Description |
| --- | --- |
| ` + "`type`" + ` | The type of the instance. |

## Attributes Reference
`

func docValueTableAll(t *testing.T, text string) []doccheck.Result {
	t.Helper()
	doc, err := docmodel.Parse("website/docs/r/page.html.markdown", []byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return DocValue{}.Check(&doccheck.Context{Doc: doc, Mode: doccheck.ModeAll})
}

func TestDocValueTableParameterMissingValuesFails(t *testing.T) {
	got := docValueForAddedBullet(t, docValueTableDOC, "| `type` |")
	if len(got) != 1 {
		t.Fatalf("want 1 finding, got %+v", got)
	}
	if got[0].Line != 7 {
		t.Errorf("line = %d, want 7", got[0].Line)
	}
	wantMsg := "`type` adds no documented value domain, default, example or authoritative reference: The type of the instance."
	if got[0].Message != wantMsg {
		t.Errorf("message = %q, want %q", got[0].Message, wantMsg)
	}
}

func TestDocValueTableParameterDocumentedPasses(t *testing.T) {
	doc := strings.Replace(docValueTableDOC,
		"| `type` | The type of the instance. |",
		"| `type` | The type of the instance. Valid values: `Standard`, `Performance`. |", 1)
	if got := docValueForAddedBullet(t, doc, "| `type` |"); len(got) != 0 {
		t.Fatalf("documented table parameter judged, got %+v", got)
	}
}

func TestDocValueTableParameterAllMode(t *testing.T) {
	got := docValueTableAll(t, docValueTableDOC)
	if len(got) != 1 || got[0].Line != 7 {
		t.Fatalf("want 1 finding at line 7, got %+v", got)
	}
}

func TestDocValueNestedBlockTableParameterAllMode(t *testing.T) {
	text := strings.Join([]string{
		"## Argument Reference",
		"",
		"* `extend_info` - (Optional, String) The extend information.",
		"",
		"### `extend_info`",
		"",
		"The `extend_info` block supports:",
		"",
		"| Parameter | Description |",
		"| --- | --- |",
		"| `status` | The status value. |",
		"",
		"## Attributes Reference",
		"",
	}, "\n")
	got := docValueTableAll(t, text)
	if len(got) != 1 || got[0].Line != 11 || !strings.Contains(got[0].Message, "`status`") {
		t.Fatalf("want status at line 11 in nested table, got %+v", got)
	}
}

func TestDocValueValueHeaderTableIgnored(t *testing.T) {
	text := "## Argument Reference\n\n" +
		"| Value | Brand | Grade |\n" +
		"| --- | --- | --- |\n" +
		"| `type` | WoSign | DV |\n"
	if got := docValueTableAll(t, text); len(got) != 0 {
		t.Fatalf("value-header table judged, got %+v", got)
	}
}

func TestDocValueTableOutsideArgumentSectionIgnored(t *testing.T) {
	text := "## Argument Reference\n\n" +
		"* `instance_name` - (Optional, String) The name.\n\n" +
		"## Attributes Reference\n\n" +
		"| Parameter | Description |\n" +
		"| --- | --- |\n" +
		"| `type` | The type. |\n"
	if got := docValueTableAll(t, text); len(got) != 0 {
		t.Fatalf("attributes table judged, got %+v", got)
	}
}
