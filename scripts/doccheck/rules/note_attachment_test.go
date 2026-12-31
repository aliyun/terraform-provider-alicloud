package rules

import (
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

func noteFindings(t *testing.T, text string) []doccheck.Result {
	t.Helper()
	lines := strings.Split(text, "\n")
	doc := parseRuleDoc(t, "website/docs/r/example.html.markdown", lines)
	return NoteAttachment{}.Check(&doccheck.Context{Doc: doc, Mode: doccheck.ModeAll})
}

func TestNoteAttachment(t *testing.T) {
	t.Run("missing blank line keeps correct indent", func(t *testing.T) {
		got := noteFindings(t, "* `resource_directory` - Description.\n  -> **NOTE:** Keep the block.\n")
		if len(got) != 1 {
			t.Fatalf("want 1 finding, got %+v", got)
		}
		if got[0].Line != 2 || got[0].Severity != doccheck.SeverityError {
			t.Fatalf("finding = %+v, want error at line 2", got[0])
		}
		if !strings.Contains(got[0].Message, "must be preceded by a blank line") {
			t.Errorf("message = %q, want missing blank line", got[0].Message)
		}
		if strings.Contains(got[0].Message, "indented") {
			t.Errorf("message = %q, must not ask to indent a correct line", got[0].Message)
		}
	})

	t.Run("indentation only and combined errors", func(t *testing.T) {
		for _, gap := range []string{"", "\n"} {
			t.Run("gap="+strings.ReplaceAll(gap, "\n", `\n`), func(t *testing.T) {
				text := "* `field` - Description.\n" + gap + "-> **NOTE:** Text.\n"
				wantLine := 2
				if gap != "" {
					wantLine = 3
				}
				got := noteFindings(t, text)
				if len(got) != 1 {
					t.Fatalf("want 1 finding, got %+v", got)
				}
				if got[0].Line != wantLine {
					t.Errorf("line = %d, want %d", got[0].Line, wantLine)
				}
				if !strings.Contains(got[0].Message, "must be indented to 2 spaces (found 0)") {
					t.Errorf("message = %q, want indent fix", got[0].Message)
				}
				if hasBlankLine := strings.Contains(got[0].Message, "blank line"); hasBlankLine != (gap == "") {
					t.Errorf("message = %q, blank line complaint = %v, want %v", got[0].Message, hasBlankLine, gap == "")
				}
			})
		}
	})

	t.Run("nested attribute repairs to four spaces", func(t *testing.T) {
		got := noteFindings(t, "* `parent` - Description.\n  * `child` - Description.\n -> **NOTE:** Text.\n  * `next` - Description.\n")
		if len(got) != 1 {
			t.Fatalf("want 1 finding, got %+v", got)
		}
		if got[0].Line != 3 {
			t.Errorf("line = %d, want 3", got[0].Line)
		}
		if !strings.Contains(got[0].Message, "must be indented to 4 spaces (found 1)") {
			t.Errorf("message = %q, want 4-space indent fix", got[0].Message)
		}
	})

	t.Run("warning markers are judged too", func(t *testing.T) {
		got := noteFindings(t, "* `field` - Description.\n  ~> **WARNING:** Text.\n")
		if len(got) != 1 || !strings.Contains(got[0].Message, "blank line") {
			t.Fatalf("want blank-line finding for warning, got %+v", got)
		}
	})

	t.Run("valid notes remain valid", func(t *testing.T) {
		texts := []string{
			"* `field` - Text.\n\n  -> **NOTE:** Text.\n",
			"## Notes\n\n-> **NOTE:** Resource note.\n",
			"```\n* `field` - Text.\n-> **NOTE:** Example only.\n```\n",
		}
		for _, text := range texts {
			if got := noteFindings(t, text); len(got) != 0 {
				t.Errorf("valid note reported %+v for %q", got, text)
			}
		}
	})
}
