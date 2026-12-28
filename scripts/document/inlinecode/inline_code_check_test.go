package main

import (
	"strings"
	"testing"
)

// diff is a minimal unified diff builder for the cases below: the headers and
// one hunk carry exactly the added lines under test.
func diff(path string, added ...string) string {
	var b strings.Builder
	b.WriteString("diff --git a/" + path + " b/" + path + "\n")
	b.WriteString("--- a/" + path + "\n")
	b.WriteString("+++ b/" + path + "\n")
	b.WriteString("@@ -1,0 +1," + itoa(len(added)) + " @@\n")
	for _, line := range added {
		b.WriteString("+" + line + "\n")
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func TestUnhighlightedValues(t *testing.T) {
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
		// A timeout declaration shares the word but declares a duration.
		{"timeout clause", "* `create` - (Defaults to 5 mins) Used when creating.", 0},
		{"timeout clause hours", "* `delete` - (Defaults to 3 hours) Used when deleting.", 0},
		{"timeout clause with availability note", "* `read` - (Defaults to 5 mins, Available since v2.8.0) Used when reading.", 0},
		{"timeout clause shorthand", "* `create` - (Defaults to 5m.) Used when creating.", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := checkDiff(strings.NewReader(diff("website/docs/r/demo.html.markdown", c.line)))
			if err != nil {
				t.Fatalf("checkDiff: %v", err)
			}
			if len(got) != c.want {
				t.Fatalf("want %d finding(s), got %d: %+v", c.want, len(got), got)
			}
		})
	}
}

func TestSingleQuotedValues(t *testing.T) {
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
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := checkDiff(strings.NewReader(diff("website/docs/r/demo.html.markdown", c.line)))
			if err != nil {
				t.Fatalf("checkDiff: %v", err)
			}
			quoted := 0
			for _, f := range got {
				if strings.Contains(f.reason, "quote") {
					quoted++
				}
			}
			if quoted != c.want {
				t.Fatalf("want %d quote finding(s), got %d: %+v", c.want, quoted, got)
			}
		})
	}
}

func TestBareAttributeNames(t *testing.T) {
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
		// A link anchor is machine syntax, not prose.
		{"link anchor", "* `x` - (Optional) The block. See [`x`](#environment_info-sub_items) below.", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := checkDiff(strings.NewReader(diff("website/docs/r/demo.html.markdown", c.line)))
			if err != nil {
				t.Fatalf("checkDiff: %v", err)
			}
			bare := 0
			for _, f := range got {
				if strings.Contains(f.reason, "attribute name") {
					bare++
				}
			}
			if bare != c.want {
				t.Fatalf("want %d bare-name finding(s), got %d: %+v", c.want, bare, got)
			}
		})
	}
}

func TestOnlyAddedDocumentationLinesAreJudged(t *testing.T) {
	raw := strings.Join([]string{
		"diff --git a/website/docs/r/demo.html.markdown b/website/docs/r/demo.html.markdown",
		"--- a/website/docs/r/demo.html.markdown",
		"+++ b/website/docs/r/demo.html.markdown",
		"@@ -1,3 +1,3 @@",
		" * `stock` - Default value: false.",
		"-* `removed` - Valid values: 'Old'.",
		"+* `fixed` - Valid values: `New`.",
		"",
	}, "\n")

	got, err := checkDiff(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("checkDiff: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("stock and deleted lines must not be judged, got %+v", got)
	}
}

func TestNonDocumentationPathsAreIgnored(t *testing.T) {
	line := "* `x` - Default value: false."
	for _, path := range []string{"alicloud/resource.go", "scripts/ci/notes.md"} {
		got, err := checkDiff(strings.NewReader(diff(path, line)))
		if err != nil {
			t.Fatalf("checkDiff: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("%s must not be judged, got %+v", path, got)
		}
	}
}

func TestLineNumbersFollowTheNewSide(t *testing.T) {
	raw := strings.Join([]string{
		"diff --git a/website/docs/d/demo.html.markdown b/website/docs/d/demo.html.markdown",
		"--- a/website/docs/d/demo.html.markdown",
		"+++ b/website/docs/d/demo.html.markdown",
		"@@ -40,2 +40,3 @@",
		" * `stock` - unchanged.",
		"+* `added` - Default value: false.",
		" * `tail` - unchanged.",
		"",
	}, "\n")

	got, err := checkDiff(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("checkDiff: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 finding, got %+v", got)
	}
	if got[0].line != 41 {
		t.Fatalf("want line 41 on the new side, got %d", got[0].line)
	}
}

// A fenced block is sample code: its quotes are syntax, and replacing them with
// backticks would break the example.
func TestFencedCodeBlocksAreNotJudged(t *testing.T) {
	raw := strings.Join([]string{
		"diff --git a/website/docs/r/demo.html.markdown b/website/docs/r/demo.html.markdown",
		"--- a/website/docs/r/demo.html.markdown",
		"+++ b/website/docs/r/demo.html.markdown",
		"@@ -1,1 +1,5 @@",
		" Some prose.",
		"+```hcl",
		"+content = \"print('hello')\"",
		"+```",
		"",
	}, "\n")

	got, err := checkDiff(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("checkDiff: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("sample code must not be judged, got %+v", got)
	}
}

func TestProseAfterAFencedBlockIsJudgedAgain(t *testing.T) {
	raw := strings.Join([]string{
		"diff --git a/website/docs/r/demo.html.markdown b/website/docs/r/demo.html.markdown",
		"--- a/website/docs/r/demo.html.markdown",
		"+++ b/website/docs/r/demo.html.markdown",
		"@@ -1,1 +1,5 @@",
		" ```hcl",
		" content = \"print('hello')\"",
		" ```",
		"+* `x` - Default value: false.",
		"",
	}, "\n")

	got, err := checkDiff(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("checkDiff: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 finding after the fence, got %+v", got)
	}
}
