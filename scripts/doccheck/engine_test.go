package doccheck

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type fakeRule struct {
	id        string
	addedOnly bool
	calls     int
	fn        func(ctx *Context) []Result
}

func (r *fakeRule) ID() string           { return r.id }
func (r *fakeRule) UsesAddedLines() bool { return r.addedOnly }
func (r *fakeRule) Check(ctx *Context) []Result {
	r.calls++
	if r.fn == nil {
		return nil
	}
	return r.fn(ctx)
}

func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	repo := t.TempDir()
	for name, content := range files {
		p := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

func writeDiff(t *testing.T, diff string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "changes.diff")
	if err := os.WriteFile(p, []byte(diff), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunAllMode(t *testing.T) {
	repo := writeRepo(t, map[string]string{
		"website/docs/r/a.html.markdown": "# a\n\n* `x` - (Required) X.\n",
		"website/docs/d/b.html.markdown": "# b\n",
		"website/docs/r/ignore.txt":      "not a doc\n",
		"website/other/c.markdown":       "# outside docs root\n",
	})
	always := &fakeRule{id: "test/always", fn: func(ctx *Context) []Result {
		if ctx.Mode != ModeAll {
			return []Result{{Message: "unexpected mode " + string(ctx.Mode)}}
		}
		if ctx.Change != nil {
			return []Result{{Message: "all mode must not carry a FileChange"}}
		}
		return []Result{
			{Line: 3, Message: "broken bullet"},
			{Severity: SeverityWarning, Message: "page warning"},
		}
	}}
	added := &fakeRule{id: "test/added", addedOnly: true, fn: func(ctx *Context) []Result {
		if len(ctx.AddedLines()) != ctx.Doc.NumLines {
			return []Result{{Message: "AddedLines does not cover the whole page"}}
		}
		if !ctx.IsAddedLine(1) || ctx.IsAddedLine(0) || ctx.IsAddedLine(ctx.Doc.NumLines+1) {
			return []Result{{Message: "IsAddedLine bounds wrong"}}
		}
		return []Result{{Severity: SeverityInfo, Message: "added rule ran"}}
	}}
	reg := NewRegistry()
	if err := reg.Register(always, added); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(reg, Options{RepoDir: repo})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Mode != ModeAll {
		t.Errorf("Mode = %q, want all", rep.Mode)
	}
	want := []Result{
		{Rule: "test/added", Path: "website/docs/d/b.html.markdown", Line: 0, Severity: SeverityInfo, Message: "added rule ran"},
		{Rule: "test/always", Path: "website/docs/d/b.html.markdown", Line: 0, Severity: SeverityWarning, Message: "page warning"},
		{Rule: "test/always", Path: "website/docs/d/b.html.markdown", Line: 3, Severity: SeverityError, Message: "broken bullet"},
		{Rule: "test/added", Path: "website/docs/r/a.html.markdown", Line: 0, Severity: SeverityInfo, Message: "added rule ran"},
		{Rule: "test/always", Path: "website/docs/r/a.html.markdown", Line: 0, Severity: SeverityWarning, Message: "page warning"},
		{Rule: "test/always", Path: "website/docs/r/a.html.markdown", Line: 3, Severity: SeverityError, Message: "broken bullet"},
	}
	if len(rep.Results) != len(want) {
		t.Fatalf("results = %+v, want %+v", rep.Results, want)
	}
	for i := range want {
		if rep.Results[i] != want[i] {
			t.Errorf("result[%d] = %+v, want %+v", i, rep.Results[i], want[i])
		}
	}
	wantSummary := Summary{
		Rules: 2, FilesDiscovered: 2, FilesInScope: 2, FilesChecked: 2,
		Errors: 2, Warnings: 2, Infos: 2,
	}
	if rep.Summary != wantSummary {
		t.Errorf("summary = %+v, want %+v", rep.Summary, wantSummary)
	}
	if always.calls != 2 || added.calls != 2 {
		t.Errorf("rule calls always=%d added=%d, want 2 and 2", always.calls, added.calls)
	}
	if code := ExitCode(rep); code != 1 {
		t.Errorf("ExitCode = %d, want 1", code)
	}
}

const diffModeFixture = `diff --git a/README.md b/README.md
new file mode 100644
--- /dev/null
+++ b/README.md
@@ -0,0 +1 @@
+readme
diff --git a/docs/outside.md b/docs/outside.md
new file mode 100644
--- /dev/null
+++ b/docs/outside.md
@@ -0,0 +1 @@
+outside
diff --git a/website/docs/d/d.html.markdown b/website/docs/d/d.html.markdown
new file mode 100644
--- /dev/null
+++ b/website/docs/d/d.html.markdown
@@ -0,0 +1,2 @@
+# d
+body
diff --git a/website/docs/r/asset.png b/website/docs/r/asset.png
new file mode 100644
--- /dev/null
+++ b/website/docs/r/asset.png
@@ -0,0 +1 @@
+binary-ish
diff --git a/website/docs/r/b.html.markdown b/website/docs/r/b.html.markdown
--- a/website/docs/r/b.html.markdown
+++ b/website/docs/r/b.html.markdown
@@ -1 +1,2 @@
 # b
+first
diff --git a/website/docs/r/gone.html.markdown b/website/docs/r/gone.html.markdown
deleted file mode 100644
index 1111111..0000000
--- a/website/docs/r/gone.html.markdown
+++ /dev/null
@@ -1 +0,0 @@
-# gone
`

func TestRunDiffMode(t *testing.T) {
	repo := writeRepo(t, map[string]string{
		"website/docs/r/a.html.markdown": "# a\n",
		"website/docs/r/b.html.markdown": "# b\nfirst\n",
		"website/docs/d/d.html.markdown": "# d\nbody\n",
	})
	diffFile := writeDiff(t, diffModeFixture)

	always := &fakeRule{id: "test/always", fn: func(ctx *Context) []Result {
		if ctx.Mode != ModeDiff || ctx.Change == nil {
			return []Result{{Message: "diff mode must carry a FileChange"}}
		}
		var out []Result
		for _, n := range ctx.AddedLines() {
			if !ctx.IsAddedLine(n) {
				out = append(out, Result{Line: n, Message: "IsAddedLine disagrees with AddedLines"})
				continue
			}
			out = append(out, Result{Line: n, Severity: SeverityWarning, Message: "changed"})
		}
		return out
	}}
	added := &fakeRule{id: "test/added", addedOnly: true, fn: func(ctx *Context) []Result {
		var out []Result
		for _, n := range ctx.AddedLines() {
			out = append(out, Result{Line: n, Message: "added-only"})
		}
		return out
	}}
	reg := NewRegistry()
	if err := reg.Register(always, added); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(reg, Options{Mode: ModeDiff, DiffFile: diffFile, RepoDir: repo})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Mode != ModeDiff {
		t.Errorf("Mode = %q, want diff", rep.Mode)
	}
	want := []Result{
		{Rule: "test/added", Path: "website/docs/d/d.html.markdown", Line: 1, Severity: SeverityError, Message: "added-only"},
		{Rule: "test/always", Path: "website/docs/d/d.html.markdown", Line: 1, Severity: SeverityWarning, Message: "changed"},
		{Rule: "test/added", Path: "website/docs/d/d.html.markdown", Line: 2, Severity: SeverityError, Message: "added-only"},
		{Rule: "test/always", Path: "website/docs/d/d.html.markdown", Line: 2, Severity: SeverityWarning, Message: "changed"},
		{Rule: "test/added", Path: "website/docs/r/b.html.markdown", Line: 2, Severity: SeverityError, Message: "added-only"},
		{Rule: "test/always", Path: "website/docs/r/b.html.markdown", Line: 2, Severity: SeverityWarning, Message: "changed"},
	}
	if len(rep.Results) != len(want) {
		t.Fatalf("results = %+v, want %+v", rep.Results, want)
	}
	for i := range want {
		if rep.Results[i] != want[i] {
			t.Errorf("result[%d] = %+v, want %+v", i, rep.Results[i], want[i])
		}
	}
	wantSummary := Summary{
		Rules: 2, FilesDiscovered: 3, FilesInScope: 2, FilesChecked: 2, FilesSkipped: 1,
		Errors: 3, Warnings: 3,
	}
	if rep.Summary != wantSummary {
		t.Errorf("summary = %+v, want %+v", rep.Summary, wantSummary)
	}
	if always.calls != 2 || added.calls != 2 {
		t.Errorf("rule calls always=%d added=%d, want 2 and 2", always.calls, added.calls)
	}
}

func TestRunDiffOnlyDeletionSkipsAddedRule(t *testing.T) {
	repo := writeRepo(t, map[string]string{
		"website/docs/r/b.html.markdown": "# b\n",
	})
	diff := `diff --git a/website/docs/r/b.html.markdown b/website/docs/r/b.html.markdown
index 1111111..2222222 100644
--- a/website/docs/r/b.html.markdown
+++ b/website/docs/r/b.html.markdown
@@ -1,2 +1,1 @@
 # b
-first
`
	diffFile := writeDiff(t, diff)
	always := &fakeRule{id: "test/always", fn: func(ctx *Context) []Result {
		if ctx.Change == nil || ctx.Change.Status != StatusModified {
			return []Result{{Message: "unexpected change context"}}
		}
		if len(ctx.AddedLines()) != 0 {
			return []Result{{Message: "deletion-only diff reported added lines"}}
		}
		if ctx.IsAddedLine(1) {
			return []Result{{Message: "deletion-only diff reported line 1 as added"}}
		}
		return []Result{{Severity: SeverityWarning, Message: "deletion only"}}
	}}
	added := &fakeRule{id: "test/added", addedOnly: true, fn: func(ctx *Context) []Result {
		return []Result{{Message: "added-only rule must be skipped"}}
	}}
	reg := NewRegistry()
	if err := reg.Register(always, added); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(reg, Options{DiffFile: diffFile, RepoDir: repo})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(rep.Results) != 1 || rep.Results[0] != (Result{
		Rule: "test/always", Path: "website/docs/r/b.html.markdown", Line: 0, Severity: SeverityWarning, Message: "deletion only",
	}) {
		t.Errorf("results = %+v", rep.Results)
	}
	wantSummary := Summary{
		Rules: 2, FilesDiscovered: 1, FilesInScope: 1, FilesChecked: 1, Warnings: 1,
	}
	if rep.Summary != wantSummary {
		t.Errorf("summary = %+v, want %+v", rep.Summary, wantSummary)
	}
	if always.calls != 1 || added.calls != 0 {
		t.Errorf("rule calls always=%d added=%d, want 1 and 0", always.calls, added.calls)
	}
	if code := ExitCode(rep); code != 0 {
		t.Errorf("ExitCode = %d, want 0", code)
	}
}

func TestRunDiffRejectsEscapingPath(t *testing.T) {
	repo := writeRepo(t, map[string]string{
		"website/docs/r/a.html.markdown": "# a\n",
	})
	diff := `diff --git a/website/docs/../../../evil.html.markdown b/website/docs/../../../evil.html.markdown
new file mode 100644
--- /dev/null
+++ b/website/docs/../../../evil.html.markdown
@@ -0,0 +1 @@
+# evil
`
	rep, err := Run(nil, Options{DiffFile: writeDiff(t, diff), RepoDir: repo})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(rep.Results) != 1 {
		t.Fatalf("results = %+v, want 1 escape finding", rep.Results)
	}
	got := rep.Results[0]
	if got.Rule != "doc/read" || got.Path != "website/docs/../../../evil.html.markdown" || got.Severity != SeverityError {
		t.Errorf("escape result = %+v", got)
	}
	if !strings.Contains(got.Message, "escapes repository") {
		t.Errorf("escape message = %q", got.Message)
	}
	wantSummary := Summary{
		FilesDiscovered: 1, FilesInScope: 1, FilesSkipped: 1, FilesFailed: 1, Errors: 1,
	}
	if rep.Summary != wantSummary {
		t.Errorf("summary = %+v, want %+v", rep.Summary, wantSummary)
	}
	if code := ExitCode(rep); code != 1 {
		t.Errorf("ExitCode = %d, want 1", code)
	}
}

func TestRunReadFailure(t *testing.T) {
	repo := writeRepo(t, map[string]string{
		"website/docs/r/ok.html.markdown": "# ok\n",
	})
	broken := filepath.Join(repo, "website", "docs", "r", "broken.html.markdown")
	if err := os.Symlink(filepath.Join(repo, "does-not-exist"), broken); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	rep, err := Run(nil, Options{RepoDir: repo})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(rep.Results) != 1 {
		t.Fatalf("results = %+v, want 1 read error", rep.Results)
	}
	got := rep.Results[0]
	if got.Rule != "doc/read" || got.Path != "website/docs/r/broken.html.markdown" || got.Severity != SeverityError {
		t.Errorf("read error result = %+v", got)
	}
	wantSummary := Summary{
		FilesDiscovered: 2, FilesInScope: 2, FilesChecked: 1, FilesFailed: 1, Errors: 1,
	}
	if rep.Summary != wantSummary {
		t.Errorf("summary = %+v, want %+v", rep.Summary, wantSummary)
	}
	if code := ExitCode(rep); code != 1 {
		t.Errorf("ExitCode = %d, want 1", code)
	}
}

func TestRunInputErrors(t *testing.T) {
	repo := writeRepo(t, map[string]string{
		"website/docs/r/a.html.markdown": "# a\n",
	})
	other := writeRepo(t, map[string]string{
		"website/docs/r/a.html.markdown": "# a\n",
	})
	badDiff := writeDiff(t, "this is not a diff\n")
	goodDiff := writeDiff(t, "")
	missingDiff := filepath.Join(t.TempDir(), "missing.diff")

	cases := []struct {
		name    string
		opts    Options
		wantErr string
	}{
		{"all with base/head", Options{RepoDir: repo, Mode: ModeAll, Base: "a", Head: "b"}, "cannot be combined"},
		{"all with diff file", Options{RepoDir: repo, Mode: ModeAll, DiffFile: goodDiff}, "cannot be combined"},
		{"diff without inputs", Options{RepoDir: repo, Mode: ModeDiff}, "diff mode requires"},
		{"diff file and base/head", Options{RepoDir: repo, DiffFile: goodDiff, Base: "a", Head: "b"}, "mutually exclusive"},
		{"missing diff file", Options{RepoDir: repo, DiffFile: missingDiff}, "read diff"},
		{"bad diff content", Options{RepoDir: repo, DiffFile: badDiff}, "unified diff"},
		{"unknown mode", Options{RepoDir: repo, Mode: Mode("weird")}, "unknown mode"},
		{"root escapes repo", Options{RepoDir: repo, Root: "../outside"}, "outside repository"},
		{"absolute root outside repo", Options{RepoDir: repo, Root: filepath.Join(other, "website", "docs")}, "outside repository"},
		{"missing root", Options{RepoDir: repo, Root: "website/docs-missing"}, "discover docs"},
	}
	for _, tc := range cases {
		if _, err := Run(nil, tc.opts); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		} else if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: error = %q, want substring %q", tc.name, err, tc.wantErr)
		}
	}
}

func TestRunGitDiffMode(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git not available: %v", err)
	}
	repo := t.TempDir()
	runGit(t, repo, "-c", "init.defaultBranch=main", "init", "-q")
	runGit(t, repo, "config", "user.email", "doccheck@example.com")
	runGit(t, repo, "config", "user.name", "Doccheck Test")
	// Keep user-level hooks out of the throwaway repository.
	runGit(t, repo, "config", "core.hooksPath", filepath.Join(repo, ".git", "no-hooks"))

	if err := os.MkdirAll(filepath.Join(repo, "website", "docs", "r"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "website", "docs", "r", "a.html.markdown"), []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "base")
	base := strings.TrimSpace(runGit(t, repo, "rev-parse", "HEAD"))

	if err := os.WriteFile(filepath.Join(repo, "website", "docs", "r", "a.html.markdown"), []byte("# a\nsecond\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "website", "docs", "r", "b.html.markdown"), []byte("# b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "head")
	head := strings.TrimSpace(runGit(t, repo, "rev-parse", "HEAD"))

	added := &fakeRule{id: "test/added", addedOnly: true, fn: func(ctx *Context) []Result {
		var out []Result
		for _, n := range ctx.AddedLines() {
			out = append(out, Result{Line: n, Severity: SeverityWarning, Message: "added"})
		}
		return out
	}}
	reg := NewRegistry()
	if err := reg.Register(added); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(reg, Options{RepoDir: repo, Base: base, Head: head})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Mode != ModeDiff {
		t.Errorf("Mode = %q, want diff", rep.Mode)
	}
	want := []Result{
		{Rule: "test/added", Path: "website/docs/r/a.html.markdown", Line: 2, Severity: SeverityWarning, Message: "added"},
		{Rule: "test/added", Path: "website/docs/r/b.html.markdown", Line: 1, Severity: SeverityWarning, Message: "added"},
	}
	if len(rep.Results) != len(want) {
		t.Fatalf("results = %+v, want %+v", rep.Results, want)
	}
	for i := range want {
		if rep.Results[i] != want[i] {
			t.Errorf("result[%d] = %+v, want %+v", i, rep.Results[i], want[i])
		}
	}
	wantSummary := Summary{
		Rules: 1, FilesDiscovered: 2, FilesInScope: 2, FilesChecked: 2, Warnings: 2,
	}
	if rep.Summary != wantSummary {
		t.Errorf("summary = %+v, want %+v", rep.Summary, wantSummary)
	}
	if code := ExitCode(rep); code != 0 {
		t.Errorf("ExitCode = %d, want 0", code)
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func TestRegistryRegister(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(nil); err == nil {
		t.Error("Register(nil) = nil, want error")
	}
	if err := reg.Register(&fakeRule{id: "  "}); err == nil {
		t.Error("Register(empty ID) = nil, want error")
	}
	first := &fakeRule{id: "a"}
	second := &fakeRule{id: "b"}
	if err := reg.Register(first, second); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := reg.Register(&fakeRule{id: "a"}); err == nil {
		t.Error("Register(duplicate ID) = nil, want error")
	}
	got := reg.Rules()
	if len(got) != 2 || got[0].ID() != "a" || got[1].ID() != "b" {
		t.Fatalf("Rules = %+v", got)
	}
	got[0] = nil
	if reg.Rules()[0] == nil {
		t.Error("Rules must return a copy")
	}
	var nilReg *Registry
	if nilReg.Rules() != nil {
		t.Error("nil registry Rules must be nil")
	}
}

func TestRegistryFilter(t *testing.T) {
	reg := NewRegistry()
	a, b, c := &fakeRule{id: "a"}, &fakeRule{id: "b"}, &fakeRule{id: "c"}
	if err := reg.Register(a, b, c); err != nil {
		t.Fatal(err)
	}
	same, err := reg.Filter()
	if err != nil || same != reg {
		t.Fatalf("Filter() = %v, %v; want original registry", same, err)
	}
	got, err := reg.Filter("c", "a")
	if err != nil {
		t.Fatalf("Filter: %v", err)
	}
	ids := []string{}
	for _, r := range got.Rules() {
		ids = append(ids, r.ID())
	}
	if len(ids) != 2 || ids[0] != "a" || ids[1] != "c" {
		t.Errorf("filtered rule order = %v, want [a c]", ids)
	}
	if _, err := reg.Filter("missing"); err == nil || !strings.Contains(err.Error(), "unknown rule") {
		t.Errorf("Filter(missing) error = %v", err)
	}
	if _, err := reg.Filter("a", "  "); err == nil || !strings.Contains(err.Error(), "empty rule ID") {
		t.Errorf("Filter(empty) error = %v", err)
	}
	var nilReg *Registry
	if _, err := nilReg.Filter("a"); err == nil {
		t.Error("nil registry Filter = nil error, want unknown rule")
	}
}

func TestRegistryFilterDuplicateID(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(&fakeRule{id: "a"}, &fakeRule{id: "b"}); err != nil {
		t.Fatal(err)
	}
	got, err := reg.Filter("a", "a")
	if err != nil {
		t.Fatalf("Filter: %v", err)
	}
	if n := len(got.Rules()); n != 1 {
		t.Errorf("Filter(a, a) rules = %d, want 1", n)
	}
}

func TestRunExplicitFiles(t *testing.T) {
	repo := writeRepo(t, map[string]string{
		"website/docs/r/a.html.markdown": "# a\n\n* `x` - A.\n",
		"website/docs/r/b.html.markdown": "# b\n",
	})
	abs := filepath.Join(repo, "website", "docs", "r", "b.html.markdown")
	always := &fakeRule{id: "test/always", fn: func(ctx *Context) []Result {
		if ctx.Mode != ModeAll || ctx.Change != nil {
			return []Result{{Message: "explicit files must run in all mode without a change"}}
		}
		return []Result{{Message: "checked"}}
	}}
	reg := NewRegistry()
	if err := reg.Register(always); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(reg, Options{
		RepoDir: repo,
		Files:   []string{"./website/docs/r/a.html.markdown", abs, "website/docs/r/a.html.markdown"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := []Result{
		{Rule: "test/always", Path: "website/docs/r/a.html.markdown", Severity: SeverityError, Message: "checked"},
		{Rule: "test/always", Path: "website/docs/r/b.html.markdown", Severity: SeverityError, Message: "checked"},
	}
	if len(rep.Results) != len(want) {
		t.Fatalf("results = %+v, want %+v", rep.Results, want)
	}
	for i := range want {
		if rep.Results[i] != want[i] {
			t.Errorf("result[%d] = %+v, want %+v", i, rep.Results[i], want[i])
		}
	}
	wantSummary := Summary{Rules: 1, FilesDiscovered: 2, FilesInScope: 2, FilesChecked: 2, Errors: 2}
	if rep.Summary != wantSummary {
		t.Errorf("summary = %+v, want %+v", rep.Summary, wantSummary)
	}
	if always.calls != 2 {
		t.Errorf("rule calls = %d, want 2", always.calls)
	}
}

func TestRunExplicitFilesInputErrors(t *testing.T) {
	repo := writeRepo(t, map[string]string{
		"website/docs/r/a.html.markdown": "# a\n",
	})
	outside := writeRepo(t, map[string]string{
		"website/docs/r/a.html.markdown": "# a\n",
	})
	diffFile := writeDiff(t, "")
	cases := []struct {
		name    string
		opts    Options
		wantErr string
	}{
		{"files with diff file", Options{RepoDir: repo, Files: []string{"website/docs/r/a.html.markdown"}, DiffFile: diffFile}, "cannot be combined"},
		{"files with base/head", Options{RepoDir: repo, Files: []string{"website/docs/r/a.html.markdown"}, Base: "a", Head: "b"}, "cannot be combined"},
		{"files with diff mode", Options{RepoDir: repo, Files: []string{"website/docs/r/a.html.markdown"}, Mode: ModeDiff}, "cannot be combined"},
		{"escaping relative path", Options{RepoDir: repo, Files: []string{"../outside.md"}}, "escapes repository"},
		{"escaping absolute path", Options{RepoDir: repo, Files: []string{filepath.Join(outside, "website", "docs", "r", "a.html.markdown")}}, "escapes repository"},
		{"empty path", Options{RepoDir: repo, Files: []string{"  "}}, "empty documentation path"},
		{"dot path", Options{RepoDir: repo, Files: []string{"."}}, "not a documentation page"},
	}
	for _, tc := range cases {
		if _, err := Run(nil, tc.opts); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		} else if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: error = %q, want substring %q", tc.name, err, tc.wantErr)
		}
	}
}

func TestReportFormatting(t *testing.T) {
	rep := &Report{
		Mode: ModeAll,
		Results: []Result{
			{Rule: "r2", Path: "b.md", Line: 0, Severity: SeverityWarning, Message: "page"},
			{Rule: "r1", Path: "b.md", Line: 2, Severity: SeverityError, Message: "line"},
			{Rule: "r1", Path: "a.md", Line: 1, Severity: SeverityInfo, Message: "info"},
		},
	}
	rep.finalize()
	wantOrder := []string{"a.md", "b.md", "b.md"}
	for i, p := range wantOrder {
		if rep.Results[i].Path != p {
			t.Errorf("result[%d].Path = %q, want %q", i, rep.Results[i].Path, p)
		}
	}
	if rep.Results[1].Line != 0 || rep.Results[2].Line != 2 {
		t.Errorf("line ordering = %+v", rep.Results)
	}
	if rep.Summary.Errors != 1 || rep.Summary.Warnings != 1 || rep.Summary.Infos != 1 {
		t.Errorf("summary counts = %+v", rep.Summary)
	}
	if code := ExitCode(rep); code != 1 {
		t.Errorf("ExitCode = %d, want 1", code)
	}
	if code := ExitCode(&Report{}); code != 0 {
		t.Errorf("ExitCode(empty) = %d, want 0", code)
	}
	if code := ExitCode(nil); code != 2 {
		t.Errorf("ExitCode(nil) = %d, want 2", code)
	}

	var buf bytes.Buffer
	WriteText(&buf, rep)
	wantText := "a.md:1: info [r1] info\n" +
		"b.md: warning [r2] page\n" +
		"b.md:2: error [r1] line\n" +
		"doccheck summary: mode=all rules=0 discovered=0 in_scope=0 checked=0 skipped=0 failed=0 errors=1 warnings=1 infos=1\n"
	if buf.String() != wantText {
		t.Errorf("WriteText =\n%s\nwant\n%s", buf.String(), wantText)
	}

	buf.Reset()
	if err := WriteJSON(&buf, rep); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Error("WriteJSON must end with a newline")
	}
	var decoded Report
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("WriteJSON produced invalid JSON: %v", err)
	}
	if decoded.Mode != ModeAll || len(decoded.Results) != 3 || decoded.Summary.Errors != 1 {
		t.Errorf("decoded report = %+v", decoded)
	}
}
