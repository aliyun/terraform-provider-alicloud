package doccheck

import (
	"reflect"
	"strings"
	"testing"
)

const sampleUnifiedDiff = `diff --git a/website/docs/r/a.html.markdown b/website/docs/r/a.html.markdown
index 1111111..2222222 100644
--- a/website/docs/r/a.html.markdown
+++ b/website/docs/r/a.html.markdown
@@ -1,3 +1,4 @@
 line1
+added at 2
 line2
 line3
@@ -10,2 +11,3 @@
 line10
+added at 12
 line11
diff --git a/website/docs/r/new.html.markdown b/website/docs/r/new.html.markdown
new file mode 100644
index 0000000..3333333
--- /dev/null
+++ b/website/docs/r/new.html.markdown
@@ -0,0 +1,2 @@
+# New
+body
diff --git a/website/docs/r/gone.html.markdown b/website/docs/r/gone.html.markdown
deleted file mode 100644
index 3333333..0000000
--- a/website/docs/r/gone.html.markdown
+++ /dev/null
@@ -1,2 +0,0 @@
-# Gone
-body
diff --git a/website/docs/r/old.html.markdown b/website/docs/r/renamed.html.markdown
similarity index 80%
rename from website/docs/r/old.html.markdown
rename to website/docs/r/renamed.html.markdown
index 4444444..5555555 100644
--- a/website/docs/r/old.html.markdown
+++ b/website/docs/r/renamed.html.markdown
@@ -1,2 +1,2 @@
 # Old
-renamed
+renamed now
`

func TestParseUnifiedDiff(t *testing.T) {
	changes, err := ParseUnifiedDiff([]byte(sampleUnifiedDiff))
	if err != nil {
		t.Fatalf("ParseUnifiedDiff: %v", err)
	}
	if len(changes) != 4 {
		t.Fatalf("len(changes) = %d, want 4: %+v", len(changes), changes)
	}

	mod := changes[0]
	if mod.Path != "website/docs/r/a.html.markdown" || mod.OldPath != "website/docs/r/a.html.markdown" {
		t.Errorf("modified paths = %q / %q", mod.OldPath, mod.Path)
	}
	if mod.Status != StatusModified {
		t.Errorf("modified status = %q", mod.Status)
	}
	if !reflect.DeepEqual(mod.AddedLines, []int{2, 12}) {
		t.Errorf("modified added lines = %v, want [2 12]", mod.AddedLines)
	}
	if len(mod.RemovedLines) != 0 {
		t.Errorf("modified removed lines = %v, want none", mod.RemovedLines)
	}
	if !mod.IsAdded(2) || !mod.IsAdded(12) || mod.IsAdded(1) || mod.IsAdded(3) {
		t.Errorf("IsAdded mismatch on %v", mod.AddedLines)
	}
	if !mod.HasAddedLines() {
		t.Error("HasAddedLines = false for modified file")
	}

	added := changes[1]
	if added.Path != "website/docs/r/new.html.markdown" || added.OldPath != "" {
		t.Errorf("added paths = %q / %q", added.OldPath, added.Path)
	}
	if added.Status != StatusAdded {
		t.Errorf("added status = %q", added.Status)
	}
	if !reflect.DeepEqual(added.AddedLines, []int{1, 2}) {
		t.Errorf("added lines = %v, want [1 2]", added.AddedLines)
	}

	deleted := changes[2]
	if deleted.Path != "website/docs/r/gone.html.markdown" {
		t.Errorf("deleted path = %q", deleted.Path)
	}
	if deleted.Status != StatusDeleted {
		t.Errorf("deleted status = %q", deleted.Status)
	}
	if !reflect.DeepEqual(deleted.RemovedLines, []int{1, 2}) {
		t.Errorf("deleted removed lines = %v, want [1 2]", deleted.RemovedLines)
	}
	if !reflect.DeepEqual(deleted.RemovedTexts, []string{"# Gone", "body"}) {
		t.Errorf("deleted removed texts = %q, want [\"# Gone\" \"body\"]", deleted.RemovedTexts)
	}
	if deleted.HasAddedLines() {
		t.Error("deleted HasAddedLines = true")
	}

	renamed := changes[3]
	if renamed.OldPath != "website/docs/r/old.html.markdown" || renamed.Path != "website/docs/r/renamed.html.markdown" {
		t.Errorf("renamed paths = %q / %q", renamed.OldPath, renamed.Path)
	}
	if renamed.Status != StatusRenamed {
		t.Errorf("renamed status = %q", renamed.Status)
	}
	if !reflect.DeepEqual(renamed.AddedLines, []int{2}) || !reflect.DeepEqual(renamed.RemovedLines, []int{2}) {
		t.Errorf("renamed lines added=%v removed=%v", renamed.AddedLines, renamed.RemovedLines)
	}
	if !reflect.DeepEqual(renamed.RemovedTexts, []string{"renamed"}) {
		t.Errorf("renamed removed texts = %q, want [renamed]", renamed.RemovedTexts)
	}
}

func TestParseUnifiedDiffCRLF(t *testing.T) {
	crlf := strings.ReplaceAll(sampleUnifiedDiff, "\n", "\r\n")
	changes, err := ParseUnifiedDiff([]byte(crlf))
	if err != nil {
		t.Fatalf("ParseUnifiedDiff CRLF: %v", err)
	}
	if len(changes) != 4 {
		t.Fatalf("len(changes) = %d, want 4", len(changes))
	}
	if !reflect.DeepEqual(changes[0].AddedLines, []int{2, 12}) {
		t.Errorf("added lines = %v, want [2 12]", changes[0].AddedLines)
	}
}

func TestParseUnifiedDiffPlain(t *testing.T) {
	diff := "--- a/website/docs/r/a.html.markdown\n" +
		"+++ b/website/docs/r/a.html.markdown\n" +
		"@@ -1 +1 @@\n" +
		"-old\n" +
		"+new\n"
	changes, err := ParseUnifiedDiff([]byte(diff))
	if err != nil {
		t.Fatalf("ParseUnifiedDiff plain: %v", err)
	}
	if len(changes) != 1 {
		t.Fatalf("len(changes) = %d, want 1", len(changes))
	}
	c := changes[0]
	if c.OldPath != "website/docs/r/a.html.markdown" || c.Path != "website/docs/r/a.html.markdown" {
		t.Errorf("paths = %q / %q", c.OldPath, c.Path)
	}
	if !reflect.DeepEqual(c.AddedLines, []int{1}) || !reflect.DeepEqual(c.RemovedLines, []int{1}) {
		t.Errorf("lines added=%v removed=%v", c.AddedLines, c.RemovedLines)
	}
	if !reflect.DeepEqual(c.RemovedTexts, []string{"old"}) {
		t.Errorf("removed texts = %q, want [old]", c.RemovedTexts)
	}
}

func TestParseUnifiedDiffEdges(t *testing.T) {
	for _, input := range []string{"", "\n", "   \n"} {
		changes, err := ParseUnifiedDiff([]byte(input))
		if err != nil {
			t.Errorf("ParseUnifiedDiff(%q) error = %v, want nil", input, err)
		}
		if len(changes) != 0 {
			t.Errorf("ParseUnifiedDiff(%q) = %+v, want empty", input, changes)
		}
	}

	bad := []struct {
		name  string
		input string
	}{
		{"garbage", "this is not a diff\n"},
		{"hunk without file", "@@ -1 +1 @@\n-a\n+b\n"},
		{"malformed hunk", "--- a/x.md\n+++ b/x.md\n@@ nope @@\n"},
		{"truncated hunk", "--- a/x.md\n+++ b/x.md\n@@ -1,2 +1,2 @@\n line1\n"},
		{"added beyond count", "--- a/x.md\n+++ b/x.md\n@@ -1,1 +1,1 @@\n+a\n+b\n"},
	}
	for _, tc := range bad {
		if _, err := ParseUnifiedDiff([]byte(tc.input)); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}

func TestFileChangeNilSafe(t *testing.T) {
	var c *FileChange
	if c.IsAdded(1) || c.HasAddedLines() {
		t.Error("nil FileChange must not report added lines")
	}
}
