package rules

import (
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

func inlineLineFindings(t *testing.T, line string) []doccheck.Result {
	t.Helper()
	return inlineFindings(t, []string{line}, []int{1})
}

func inlineFindings(t *testing.T, lines []string, added []int) []doccheck.Result {
	t.Helper()
	doc := parseRuleDoc(t, "website/docs/r/demo.html.markdown", lines)
	return InlineCode{}.Check(&doccheck.Context{
		Doc:    doc,
		Mode:   doccheck.ModeDiff,
		Change: &doccheck.FileChange{Path: doc.Path, AddedLines: added},
	})
}

// countMessages counts findings whose message mentions sub.
func countMessages(results []doccheck.Result, sub string) int {
	n := 0
	for _, res := range results {
		if strings.Contains(res.Message, sub) {
			n++
		}
	}
	return n
}

func TestInlineUnhighlightedValues(t *testing.T) {
	cases := []struct {
		name string
		line string
		want int
	}{
		{"bare enum default", "* `x` - (Optional) Default value: false.", 1},
		{"bare enum default with value keyword", "* `x` - Default Value: HTTP.", 1},
		{"backticked default", "* `x` - (Optional) Default value: `false`.", 0},
		{"defaults to backticked", "* `x` - Defaults to `60`.", 0},
		{"defaults to bare", "* `x` - Defaults to 60.", 1},
		{"capitalised valid values", "* `x` - Valid values: HTTP and TCP.", 1},
		{"backticked valid values", "* `x` - Valid values: `HTTP` and `TCP`.", 0},
		{"nested value list", "* `x` - Valid values:", 0},
		{"value continues next line", "* `x` - Default value:", 0},
		{"chinese colon", "* `x` - Valid values：HTTP。", 1},
		{"timeout clause", "* `create` - (Defaults to 5 mins) Used when creating.", 0},
		{"timeout clause hours", "* `delete` - (Defaults to 3 hours) Used when deleting.", 0},
		{"timeout clause with availability note", "* `read` - (Defaults to 5 mins, Available since v2.8.0) Used when reading.", 0},
		{"timeout clause shorthand", "* `create` - (Defaults to 5m.) Used when creating.", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(inlineLineFindings(t, tc.line)); got != tc.want {
				t.Fatalf("want %d finding(s), got %d", tc.want, got)
			}
		})
	}
}

func TestInlineSingleQuotedValues(t *testing.T) {
	cases := []struct {
		name string
		line string
		want int
	}{
		{"quoted enum", "* `credit_specification` - Valid values: 'Standard', 'Unlimited'.", 3},
		{"quoted attribute", "* `x` - The value of 'instance_type' decides the disk.", 1},
		{"apostrophe", "* `x` - The instance owner's name.", 0},
		{"unterminated quote", "* `scope_value` - Displayed only when 'ScopeType' is 'GROUP.", 2},
		{"backticked is fine", "* `x` - Valid values: `Standard`, `Unlimited`.", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := countMessages(inlineLineFindings(t, tc.line), "quote")
			if got != tc.want {
				t.Fatalf("want %d quote finding(s), got %d", tc.want, got)
			}
		})
	}
}

func TestInlineBareAttributeNames(t *testing.T) {
	cases := []struct {
		name string
		line string
		want int
	}{
		{"bare nested name", "* `allowed_ip_list` - The allowed ip list of the vpc_list.", 1},
		{"backticked nested name", "* `allowed_ip_list` - The allowed ip list of the `vpc_list`.", 0},
		{"prose words", "* `x` - The instance status is available.", 0},
		{"name outside a bullet", "The vpc_list field is required.", 0},
		{"nested block title", "### `vpc_list`", 0},
		{"link anchor", "* `x` - (Optional) The block. See [`x`](#environment_info-sub_items) below.", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := countMessages(inlineLineFindings(t, tc.line), "attribute name")
			if got != tc.want {
				t.Fatalf("want %d bare-name finding(s), got %d", tc.want, got)
			}
		})
	}
}

func TestInlineOnlyAddedLinesAreJudged(t *testing.T) {
	posted := "* `stock` - Default value: false.\n* `fixed` - Valid values: `New`.\n"
	got := inlineFindings(t, strings.Split(strings.TrimSuffix(posted, "\n"), "\n"), []int{2})
	if len(got) != 0 {
		t.Fatalf("stock line and clean added line must not produce findings, got %+v", got)
	}
}

func TestInlineLineNumbersFollowAddedLines(t *testing.T) {
	lines := strings.Split("* `stock` - unchanged.\n* `added` - Default value: false.\n* `tail` - unchanged.\n", "\n")
	lines = lines[:len(lines)-1]
	got := inlineFindings(t, lines, []int{2})
	if len(got) != 1 {
		t.Fatalf("want 1 finding, got %+v", got)
	}
	if got[0].Line != 2 {
		t.Fatalf("line = %d, want 2", got[0].Line)
	}
}

func TestInlineFencedCodeBlocksAreNotJudged(t *testing.T) {
	lines := []string{
		"Some prose.",
		"```hcl",
		"content = \"print('hello')\"",
		"```",
	}
	if got := inlineFindings(t, lines, []int{1, 2, 3, 4}); len(got) != 0 {
		t.Fatalf("sample code must not be judged, got %+v", got)
	}
}

func TestInlineProseAfterFencedBlockIsJudgedAgain(t *testing.T) {
	lines := []string{
		"```hcl",
		"content = \"print('hello')\"",
		"```",
		"* `x` - Default value: false.",
	}
	got := inlineFindings(t, lines, []int{4})
	if len(got) != 1 || got[0].Line != 4 {
		t.Fatalf("want 1 finding at line 4, got %+v", got)
	}
}
