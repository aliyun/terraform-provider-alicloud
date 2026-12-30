package doccheck_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// End-to-end scenarios: build the real doccheck CLIs once and run them the
// way the two CI pipelines do (docs format gate and consistency gate),
// against synthetic repository fixtures and, when not running with -short,
// against the live repository as the acceptance baseline.

var (
	buildOnce      sync.Once
	buildRoot      string
	doccheckBin    string
	consistencyBin string
	buildErr       error
)

func TestMain(m *testing.M) {
	code := m.Run()
	if buildRoot != "" {
		_ = os.RemoveAll(buildRoot)
	}
	os.Exit(code)
}

func cliBinaries(t *testing.T) (string, string) {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "doccheck-e2e-")
		if err != nil {
			buildErr = err
			return
		}
		buildRoot = dir
		doccheckBin = filepath.Join(dir, "doccheck")
		consistencyBin = filepath.Join(dir, "doccheck-consistency")
		if err := goBuild(doccheckBin, "./cmd/doccheck"); err != nil {
			buildErr = fmt.Errorf("build doccheck: %w", err)
			return
		}
		if err := goBuild(consistencyBin, "./cmd/doccheck-consistency"); err != nil {
			buildErr = fmt.Errorf("build doccheck-consistency: %w", err)
		}
	})
	if buildErr != nil {
		t.Fatalf("building scenario binaries: %v", buildErr)
	}
	return doccheckBin, consistencyBin
}

// goBuild compiles one command package into out. Tests run with their working
// directory set to the package source directory, so "./cmd/..." resolves
// inside the module.
func goBuild(out, pkg string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", out, pkg)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

type cliResult struct {
	stdout string
	stderr string
	code   int
}

func runCLI(t *testing.T, bin, dir string, args ...string) cliResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("run %s %v: %v (stderr %s)", bin, args, err, stderr.String())
		}
	}
	return cliResult{stdout: stdout.String(), stderr: stderr.String(), code: code}
}

type cliFinding struct {
	Rule     string `json:"rule"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type docsReport struct {
	Mode    string       `json:"mode"`
	Results []cliFinding `json:"results"`
	Summary struct {
		Rules           int `json:"rules"`
		FilesDiscovered int `json:"files_discovered"`
		FilesInScope    int `json:"files_in_scope"`
		FilesChecked    int `json:"files_checked"`
		FilesSkipped    int `json:"files_skipped"`
		FilesFailed     int `json:"files_failed"`
		Errors          int `json:"errors"`
		Warnings        int `json:"warnings"`
		Infos           int `json:"infos"`
	} `json:"summary"`
}

type consistencyReport struct {
	Mode    string       `json:"mode"`
	Results []cliFinding `json:"results"`
	Summary struct {
		Entities         int      `json:"entities"`
		Compared         int      `json:"compared"`
		Passed           int      `json:"passed"`
		Failed           int      `json:"failed"`
		FrameworkChecked int      `json:"framework_checked"`
		DocsUnreadable   int      `json:"docs_unreadable"`
		SchemaUnreadable int      `json:"schema_unreadable"`
		Unresolved       int      `json:"unresolved"`
		Duplicates       int      `json:"duplicates"`
		Semantic         int      `json:"semantic"`
		Errors           int      `json:"errors"`
		Warnings         int      `json:"warnings"`
		FailedNames      []string `json:"failed_names"`
	} `json:"summary"`
}

func parseDocsReport(t *testing.T, r cliResult) docsReport {
	t.Helper()
	var rep docsReport
	if err := json.Unmarshal([]byte(r.stdout), &rep); err != nil {
		t.Fatalf("parse docs JSON (code %d, stderr %q): %v\nstdout: %s", r.code, r.stderr, err, r.stdout)
	}
	return rep
}

func parseConsistencyReport(t *testing.T, r cliResult) consistencyReport {
	t.Helper()
	var rep consistencyReport
	if err := json.Unmarshal([]byte(r.stdout), &rep); err != nil {
		t.Fatalf("parse consistency JSON (code %d, stderr %q): %v\nstdout: %s", r.code, r.stderr, err, r.stdout)
	}
	return rep
}

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

// gitCmd runs one git command in dir and returns its raw stdout.
func gitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.String()
}

func gitTrim(t *testing.T, dir string, args ...string) string {
	t.Helper()
	return strings.TrimSpace(gitCmd(t, dir, args...))
}

func initRepo(t *testing.T, dir string) {
	t.Helper()
	gitTrim(t, dir, "init", "-q", "-b", "master")
	gitTrim(t, dir, "config", "core.hooksPath", "/dev/null")
	gitTrim(t, dir, "config", "commit.gpgsign", "false")
	gitTrim(t, dir, "config", "user.name", "Doccheck Scenario")
	gitTrim(t, dir, "config", "user.email", "doccheck@example.invalid")
}

func commitAll(t *testing.T, dir, message string) string {
	t.Helper()
	gitTrim(t, dir, "add", "-A")
	gitTrim(t, dir, "commit", "-qm", message)
	return gitTrim(t, dir, "rev-parse", "HEAD")
}

func diffBetween(t *testing.T, dir, from, to, name string) string {
	t.Helper()
	patch := gitCmd(t, dir, "diff", from, to)
	if patch == "" {
		t.Fatalf("git diff %s %s is empty", from, to)
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(patch), 0o644); err != nil {
		t.Fatalf("write patch: %v", err)
	}
	return path
}

// repoRoot locates the module root by walking up from the test working
// directory (the package source directory).
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			if _, err := os.Stat(filepath.Join(dir, "scripts", "doccheck")); err == nil {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not locate repository root from %s", dir)
		}
		dir = parent
	}
}

// validPage returns a documentation page that satisfies every registered
// documentation rule in all mode.
func validPage(name string) string {
	return strings.Join([]string{
		"---",
		`layout: "alicloud"`,
		`page_title: "Alicloud: alicloud_` + name + `"`,
		"description: |-",
		"  Provides a Alicloud resource.",
		"---",
		"",
		"# alicloud_" + name,
		"",
		"-> **NOTE:** Available since v1.0.0.",
		"",
		"## Example Usage",
		"",
		"```terraform",
		`resource "alicloud_` + name + `" "example" {`,
		`  name = "example"`,
		"}",
		"```",
		"",
		"## Argument Reference",
		"",
		"The following arguments are supported:",
		"",
		"* `name` - (Required) The name.",
		"",
		"## Attributes Reference",
		"",
		"* `id` - The ID of the resource.",
		"",
		"## Timeouts",
		"",
		"## Import",
		"",
		"```shell",
		"terraform import alicloud_" + name + ".example <id>",
		"```",
	}, "\n") + "\n"
}

// violationPage is validPage broken in one place for each page-level rule:
// content (hcl fence instead of terraform), doc-value (mode bullet without a
// value domain), note-attachment (NOTE without a blank line) and inline-code
// (unhighlighted default value).
func violationPage(name string) string {
	page := strings.Replace(validPage(name), "```terraform", "```hcl", 1)
	page = strings.Replace(page, "* `name` - (Required) The name.\n",
		"* `mode` - (Optional, String) The mode.\n  -> **NOTE:** Keep me.\n\n* `enabled` - (Optional, Bool) Defaults to true.\n", 1)
	return page
}

func resultsForRule(results []cliFinding, rule string) []cliFinding {
	var out []cliFinding
	for _, r := range results {
		if r.Rule == rule {
			out = append(out, r)
		}
	}
	return out
}

func hasMessage(results []cliFinding, sub string) bool {
	for _, r := range results {
		if strings.Contains(r.Message, sub) {
			return true
		}
	}
	return false
}

// TestScenarioCLIContracts verifies the command-line contract the CI
// pipelines rely on: usage errors exit 2, empty diffs are normal passes,
// malformed patches are input errors, and the registered rule table is
// stable.
func TestScenarioCLIContracts(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e scenarios skipped in -short mode")
	}
	doccheck, consistency := cliBinaries(t)
	fixture := t.TempDir()
	writeTree(t, fixture, map[string]string{
		"website/docs/r/demo.html.markdown": validPage("demo"),
		"empty.patch":                       "",
		"truncated.patch": "diff --git a/website/docs/r/demo.html.markdown b/website/docs/r/demo.html.markdown\n" +
			"--- a/website/docs/r/demo.html.markdown\n" +
			"+++ b/website/docs/r/demo.html.markdown\n" +
			"@@ -1,3 +1,3 @@\n" +
			"-removed\n" +
			"+added\n",
	})

	t.Run("rules table", func(t *testing.T) {
		res := runCLI(t, doccheck, fixture, "rules")
		if res.code != 0 {
			t.Fatalf("rules exit = %d, want 0; stderr %s", res.code, res.stderr)
		}
		want := []string{
			"doc/content\tuses_added_lines=false",
			"doc/note-attachment\tuses_added_lines=false",
			"doc/inline-code\tuses_added_lines=true",
			"doc/doc-value\tuses_added_lines=true",
			"doc/available-since\tuses_added_lines=true",
		}
		got := strings.Split(strings.TrimSpace(res.stdout), "\n")
		if len(got) != len(want) {
			t.Fatalf("rules lines = %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("rule line %d = %q, want %q", i, got[i], want[i])
			}
		}
	})

	t.Run("usage errors exit 2", func(t *testing.T) {
		cases := []struct {
			name    string
			bin     string
			args    []string
			wantErr string
		}{
			{"doccheck no arguments", doccheck, nil, "usage: doccheck"},
			{"doccheck unknown command", doccheck, []string{"bogus"}, `unknown command "bogus"`},
			{"docs all with diff", doccheck, []string{"docs", "--all", "--diff", "empty.patch"}, "--all cannot be combined"},
			{"docs stray argument", doccheck, []string{"docs", "stray"}, "unexpected arguments"},
			{"baseline requires all", doccheck, []string{"model", "--write-baseline", "base.golden", "website/docs/r/demo.html.markdown"}, "require --all"},
			{"write and compare baseline", doccheck, []string{"model", "--all", "--write-baseline", "a", "--baseline", "b"}, "mutually exclusive"},
			{"consistency all with base", consistency, []string{"--all", "--base", "abc"}, "--all cannot be combined"},
			{"consistency stray argument", consistency, []string{"stray"}, "unexpected arguments"},
			{"consistency missing diff", consistency, []string{"--diff", "missing.patch"}, ""},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				res := runCLI(t, tc.bin, fixture, tc.args...)
				if res.code != 2 {
					t.Fatalf("exit = %d, want 2; stdout %s stderr %s", res.code, res.stdout, res.stderr)
				}
				if tc.wantErr != "" && !strings.Contains(res.stderr, tc.wantErr) {
					t.Errorf("stderr %q missing %q", res.stderr, tc.wantErr)
				}
			})
		}
	})

	t.Run("truncated hunk is an input error", func(t *testing.T) {
		res := runCLI(t, doccheck, fixture, "docs", "--diff", "truncated.patch", "--json")
		if res.code != 2 {
			t.Fatalf("exit = %d, want 2; stdout %s stderr %s", res.code, res.stdout, res.stderr)
		}
		if !strings.Contains(res.stderr, "truncated hunk") {
			t.Errorf("stderr = %q, want truncated hunk", res.stderr)
		}
	})

	t.Run("empty diff passes with nothing in scope", func(t *testing.T) {
		res := runCLI(t, doccheck, fixture, "docs", "--diff", "empty.patch", "--json")
		if res.code != 0 {
			t.Fatalf("exit = %d, want 0; stderr %s", res.code, res.stderr)
		}
		rep := parseDocsReport(t, res)
		if rep.Mode != "diff" || rep.Summary.FilesInScope != 0 || rep.Summary.FilesChecked != 0 ||
			rep.Summary.Errors != 0 || rep.Summary.FilesSkipped != 1 {
			t.Fatalf("summary = %+v, want diff with 0 in scope and 1 skipped", rep.Summary)
		}
		if len(rep.Results) != 0 {
			t.Fatalf("results = %+v, want none", rep.Results)
		}
	})

	t.Run("model digest and fingerprint", func(t *testing.T) {
		first := runCLI(t, doccheck, fixture, "model", "--all", "--digest")
		if first.code != 0 {
			t.Fatalf("digest exit = %d; stderr %s", first.code, first.stderr)
		}
		fields := strings.Fields(first.stdout)
		if len(fields) < 2 || len(fields[0]) != 64 {
			t.Fatalf("digest output = %q, want <sha256>  <root>", first.stdout)
		}
		second := runCLI(t, doccheck, fixture, "model", "--all", "--digest")
		if second.stdout != first.stdout {
			t.Fatalf("digest not deterministic: %q vs %q", first.stdout, second.stdout)
		}
		fp := runCLI(t, doccheck, fixture, "model", "--fingerprint", "website/docs/r/demo.html.markdown")
		if fp.code != 0 || !strings.Contains(fp.stdout, "website/docs/r/demo.html.markdown") {
			t.Fatalf("fingerprint = %+v", fp)
		}
	})
}

// TestScenarioDocsChecks verifies the documentation check gate end to end:
// --all audits every page and reports the stock of all page rules, while
// diff mode scopes to the changed docs pages and judges the incremental rules
// on added lines only.
func TestScenarioDocsChecks(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e scenarios skipped in -short mode")
	}
	doccheck, _ := cliBinaries(t)

	t.Run("all mode audits every page rule", func(t *testing.T) {
		repo := t.TempDir()
		writeTree(t, repo, map[string]string{
			"website/docs/r/demo.html.markdown": validPage("demo"),
			"website/docs/r/bad.html.markdown":  violationPage("bad"),
		})
		res := runCLI(t, doccheck, repo, "docs", "--all", "--json")
		if res.code != 1 {
			t.Fatalf("exit = %d, want 1; stderr %s", res.code, res.stderr)
		}
		rep := parseDocsReport(t, res)
		want := []string{"doc/content", "doc/doc-value", "doc/note-attachment", "doc/inline-code"}
		if len(rep.Results) != len(want) {
			t.Fatalf("results = %+v, want one per rule %v", rep.Results, want)
		}
		for _, rule := range want {
			found := resultsForRule(rep.Results, rule)
			if len(found) != 1 {
				t.Errorf("rule %s results = %+v, want 1", rule, found)
				continue
			}
			if found[0].Severity != "error" || found[0].Line == 0 || found[0].Path != "website/docs/r/bad.html.markdown" {
				t.Errorf("rule %s finding = %+v, want a positioned error on the bad page", rule, found[0])
			}
		}
		if rep.Summary.Rules != 5 || rep.Summary.FilesDiscovered != 2 || rep.Summary.FilesInScope != 2 ||
			rep.Summary.FilesChecked != 2 || rep.Summary.FilesSkipped != 0 || rep.Summary.FilesFailed != 0 ||
			rep.Summary.Errors != 4 || rep.Summary.Warnings != 0 || rep.Summary.Infos != 0 {
			t.Errorf("summary = %+v", rep.Summary)
		}
	})

	t.Run("all mode clean corpus passes", func(t *testing.T) {
		repo := t.TempDir()
		writeTree(t, repo, map[string]string{
			"website/docs/r/demo.html.markdown": validPage("demo"),
		})
		res := runCLI(t, doccheck, repo, "docs", "--all", "--json")
		if res.code != 0 {
			t.Fatalf("exit = %d, want 0; stdout %s stderr %s", res.code, res.stdout, res.stderr)
		}
		rep := parseDocsReport(t, res)
		if rep.Summary.Errors != 0 || len(rep.Results) != 0 || rep.Summary.FilesChecked != 1 {
			t.Fatalf("report = %+v, want a clean single-page pass", rep)
		}
	})

	t.Run("diff mode scopes to changed docs and judges added lines", func(t *testing.T) {
		repo := t.TempDir()
		writeTree(t, repo, map[string]string{
			"website/docs/r/demo.html.markdown":  validPage("demo"),
			"website/docs/r/other.html.markdown": violationPage("other"),
			"CHANGELOG-v2.md":                    "## 2.5.0 (Unreleased)\n\n## 2.4.0 (November 27, 2026)\n",
		})
		initRepo(t, repo)
		base := commitAll(t, repo, "base")

		// One commit adds an attribute without value domain, an unhighlighted
		// default value and a version marker on the already released v2.4.0.
		changed := strings.Replace(validPage("demo"), "* `name` - (Required) The name.\n",
			"* `name` - (Required) The name.\n"+
				"* `mode` - (Optional, String) The mode.\n"+
				"* `enabled` - (Optional, Bool) Defaults to true.\n"+
				"* `future_field` - (Optional, String) Future field. Available since v2.4.0.\n", 1)
		writeTree(t, repo, map[string]string{"website/docs/r/demo.html.markdown": changed})
		head := commitAll(t, repo, "add violating bullets")

		res := runCLI(t, doccheck, repo, "docs", "--base", base, "--head", head, "--json")
		if res.code != 1 {
			t.Fatalf("exit = %d, want 1; stdout %s stderr %s", res.code, res.stdout, res.stderr)
		}
		rep := parseDocsReport(t, res)
		for _, rule := range []string{"doc/doc-value", "doc/inline-code", "doc/available-since"} {
			if len(resultsForRule(rep.Results, rule)) == 0 {
				t.Errorf("missing finding for %s; results = %+v", rule, rep.Results)
			}
		}
		if len(resultsForRule(rep.Results, "doc/content")) != 0 {
			t.Errorf("content rule must stay clean; results = %+v", rep.Results)
		}
		if rep.Summary.FilesDiscovered != 2 || rep.Summary.FilesInScope != 1 ||
			rep.Summary.FilesChecked != 1 || rep.Summary.FilesSkipped != 1 || rep.Summary.Errors != 3 {
			t.Errorf("summary = %+v, want 2 discovered, 1 in scope, 1 skipped, 3 errors", rep.Summary)
		}

		// The same change supplied as a pre-generated patch gives the same
		// verdict.
		patch := diffBetween(t, repo, base, head, "change.patch")
		fromFile := runCLI(t, doccheck, repo, "docs", "--diff", patch, "--json")
		if fromFile.code != 1 {
			t.Fatalf("--diff exit = %d, want 1; stderr %s", fromFile.code, fromFile.stderr)
		}
		repFile := parseDocsReport(t, fromFile)
		if repFile.Summary.FilesInScope != 1 || repFile.Summary.Errors != 3 ||
			!hasMessage(repFile.Results, "Available since v2.4.0") {
			t.Errorf("--diff report = %+v, want same scope and findings as --base/--head", repFile)
		}

		// The next unreleased version passes the available-since gate.
		next := strings.Replace(validPage("demo"), "* `name` - (Required) The name.\n",
			"* `name` - (Required) The name.\n"+
				"* `future_field` - (Optional, String) Future field. Available since v2.5.0.\n", 1)
		writeTree(t, repo, map[string]string{"website/docs/r/demo.html.markdown": next})
		head2 := commitAll(t, repo, "use unreleased version")
		ok := runCLI(t, doccheck, repo, "docs", "--base", head, "--head", head2, "--json")
		if ok.code != 0 {
			t.Fatalf("unreleased version exit = %d, want 0; stdout %s stderr %s", ok.code, ok.stdout, ok.stderr)
		}
		repOK := parseDocsReport(t, ok)
		if repOK.Summary.Errors != 0 || repOK.Summary.FilesInScope != 1 {
			t.Errorf("summary = %+v, want 1 checked page with no errors", repOK.Summary)
		}
	})
}

// TestScenarioBaselineWorkflow verifies the golden baseline workflow used
// for the full-corpus model gate: writing, clean comparison, drift on
// modified and added pages, and restoration.
func TestScenarioBaselineWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e scenarios skipped in -short mode")
	}
	doccheck, _ := cliBinaries(t)
	repo := t.TempDir()
	writeTree(t, repo, map[string]string{
		"website/docs/r/demo.html.markdown":  validPage("demo"),
		"website/docs/r/other.html.markdown": validPage("other"),
	})
	initRepo(t, repo)
	commitAll(t, repo, "base")

	baseline := filepath.Join(t.TempDir(), "corpus.golden")
	writeRes := runCLI(t, doccheck, repo, "model", "--all", "--write-baseline", baseline)
	if writeRes.code != 0 {
		t.Fatalf("write baseline exit = %d; stderr %s", writeRes.code, writeRes.stderr)
	}
	text := readFile(t, baseline)
	if !strings.Contains(text, "# doccheck model baseline v1") || !strings.Contains(text, "# files: 2") {
		t.Fatalf("baseline header missing expected metadata:\n%s", text)
	}
	var digest string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "# digest: ") {
			digest = strings.TrimSpace(strings.TrimPrefix(line, "# digest: "))
		}
	}
	if len(digest) != 64 {
		t.Fatalf("baseline digest = %q, want 64 hex chars", digest)
	}

	clean := runCLI(t, doccheck, repo, "model", "--all", "--baseline", baseline)
	if clean.code != 0 || !strings.Contains(clean.stdout, "baseline ok: 2 files, digest "+digest) {
		t.Fatalf("clean baseline = %+v, want ok with digest %s", clean, digest)
	}

	// Changing an existing page is reported as drift.
	writeTree(t, repo, map[string]string{
		"website/docs/r/demo.html.markdown": validPage("demo") + "\n",
	})
	changed := runCLI(t, doccheck, repo, "model", "--all", "--baseline", baseline)
	if changed.code != 1 || !strings.Contains(changed.stdout, "changed  website/docs/r/demo.html.markdown") {
		t.Fatalf("changed baseline = %+v, want drift on changed page", changed)
	}

	// Adding a page is reported as drift too.
	writeTree(t, repo, map[string]string{
		"website/docs/r/demo.html.markdown":  validPage("demo"),
		"website/docs/r/extra.html.markdown": validPage("extra"),
	})
	added := runCLI(t, doccheck, repo, "model", "--all", "--baseline", baseline)
	if added.code != 1 || !strings.Contains(added.stdout, "added    website/docs/r/extra.html.markdown") {
		t.Fatalf("added baseline = %+v, want drift on added page", added)
	}

	// Restoring the corpus clears the drift.
	if err := os.Remove(filepath.Join(repo, "website/docs/r/extra.html.markdown")); err != nil {
		t.Fatalf("remove extra page: %v", err)
	}
	restored := runCLI(t, doccheck, repo, "model", "--all", "--baseline", baseline)
	if restored.code != 0 || !strings.Contains(restored.stdout, "baseline ok: 2 files") {
		t.Fatalf("restored baseline = %+v, want ok", restored)
	}
}

func copyRealFile(t *testing.T, srcRoot, dstRoot, rel string) {
	t.Helper()
	content := readFile(t, filepath.Join(srcRoot, filepath.FromSlash(rel)))
	writeTree(t, dstRoot, map[string]string{rel: content})
}

func replaceLineWithPrefix(t *testing.T, content, prefix, replacement string) string {
	t.Helper()
	lines := strings.Split(content, "\n")
	replaced := false
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			lines[i] = replacement
			replaced = true
			break
		}
	}
	if !replaced {
		t.Fatalf("no line starts with %q", prefix)
	}
	return strings.Join(lines, "\n")
}

// TestScenarioConsistencyCLI runs the consistency gate through its CLI on a
// repository fixture carrying the real registration, schema source and docs
// page of alicloud_common_bandwidth_package. It covers the docs-only and
// code-only diff arrivals, legacy documentation drift, the report-only
// semantic defaults stage and the deleted-page direction.
func TestScenarioConsistencyCLI(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e scenarios skipped in -short mode")
	}
	_, consistency := cliBinaries(t)
	root := repoRoot(t)
	repo := t.TempDir()
	for _, rel := range []string{
		"alicloud/service/cbwp/register.go",
		"alicloud/service/cbwp/resource_alicloud_common_bandwidth_package.go",
		"website/docs/r/common_bandwidth_package.html.markdown",
	} {
		copyRealFile(t, root, repo, rel)
	}
	initRepo(t, repo)
	c0 := commitAll(t, repo, "base")
	pageRel := "website/docs/r/common_bandwidth_package.html.markdown"
	pagePath := filepath.Join(repo, filepath.FromSlash(pageRel))
	original := readFile(t, pagePath)

	// docs-only arrival: touching the page pulls the entity into scope.
	writeTree(t, repo, map[string]string{pageRel: original + "\n"})
	c1 := commitAll(t, repo, "touch docs")
	patch := diffBetween(t, repo, c0, c1, "docs-only.patch")
	res := runCLI(t, consistency, repo, "--diff", patch, "--json")
	if res.code != 0 {
		t.Fatalf("docs-only exit = %d, want 0; stdout %s stderr %s", res.code, res.stdout, res.stderr)
	}
	rep := parseConsistencyReport(t, res)
	if rep.Summary.Entities != 1 || rep.Summary.Compared != 1 || rep.Summary.Passed != 1 ||
		rep.Summary.Failed != 0 || rep.Summary.Errors != 0 || rep.Summary.Semantic != 0 {
		t.Fatalf("docs-only summary = %+v, want one clean legacy comparison", rep.Summary)
	}

	// code-only arrival: a source change without any docs change still
	// selects and compares the entity (acceptance criterion).
	srcRel := "alicloud/service/cbwp/resource_alicloud_common_bandwidth_package.go"
	srcPath := filepath.Join(repo, filepath.FromSlash(srcRel))
	if err := os.WriteFile(srcPath, []byte(readFile(t, srcPath)+"\n// touched\n"), 0o644); err != nil {
		t.Fatalf("touch source: %v", err)
	}
	c2 := commitAll(t, repo, "touch source only")
	patch = diffBetween(t, repo, c1, c2, "code-only.patch")
	if strings.Contains(readFile(t, patch), pageRel) {
		t.Fatalf("code-only patch unexpectedly mentions the docs page:\n%s", readFile(t, patch))
	}
	res = runCLI(t, consistency, repo, "--diff", patch, "--json")
	if res.code != 0 {
		t.Fatalf("code-only exit = %d, want 0; stdout %s stderr %s", res.code, res.stdout, res.stderr)
	}
	rep = parseConsistencyReport(t, res)
	if rep.Summary.Entities != 1 || rep.Summary.Compared != 1 || rep.Summary.Passed != 1 || rep.Summary.Failed != 0 {
		t.Fatalf("code-only summary = %+v, want the entity compared from code alone", rep.Summary)
	}

	// legacy drift: a schema field missing from the docs fails the gate.
	var withoutZone []string
	for _, line := range strings.Split(original, "\n") {
		if !strings.HasPrefix(line, "* `zone` - ") {
			withoutZone = append(withoutZone, line)
		}
	}
	if len(withoutZone) == len(strings.Split(original, "\n")) {
		t.Fatalf("fixture page no longer documents `zone`")
	}
	writeTree(t, repo, map[string]string{pageRel: strings.Join(withoutZone, "\n")})
	c3 := commitAll(t, repo, "drop zone bullet")
	patch = diffBetween(t, repo, c2, c3, "missing-field.patch")
	res = runCLI(t, consistency, repo, "--diff", patch, "--json")
	if res.code != 1 {
		t.Fatalf("missing-field exit = %d, want 1; stdout %s stderr %s", res.code, res.stdout, res.stderr)
	}
	rep = parseConsistencyReport(t, res)
	if rep.Summary.Failed != 1 || rep.Summary.Passed != 0 || rep.Summary.Errors == 0 ||
		len(rep.Summary.FailedNames) != 1 || rep.Summary.FailedNames[0] != "alicloud_common_bandwidth_package" {
		t.Errorf("missing-field summary = %+v", rep.Summary)
	}
	if !hasMessage(rep.Results, "'zone' is not found in the docs") {
		t.Errorf("missing-field results = %+v, want the zone drift", rep.Results)
	}

	// legacy drift: a docs-only field absent from the schema fails too.
	withGhost := strings.Replace(original, "\n## Attributes Reference",
		"\n* `ghost_field` - (Optional, String) Ghost field.\n\n## Attributes Reference", 1)
	if withGhost == original {
		t.Fatalf("fixture page has no Attributes Reference section")
	}
	writeTree(t, repo, map[string]string{pageRel: withGhost})
	c4 := commitAll(t, repo, "add ghost bullet")
	patch = diffBetween(t, repo, c3, c4, "extra-field.patch")
	res = runCLI(t, consistency, repo, "--diff", patch, "--json")
	if res.code != 1 {
		t.Fatalf("extra-field exit = %d, want 1; stdout %s stderr %s", res.code, res.stdout, res.stderr)
	}
	rep = parseConsistencyReport(t, res)
	if !hasMessage(rep.Results, "'ghost_field' which described in the docs not found in the resource schema") {
		t.Errorf("extra-field results = %+v, want the ghost field drift", rep.Results)
	}

	// semantic stage: a wrong documented default is a warning under the
	// semantic rule only, report-only, and leaves the legacy verdict and the
	// exit code green.
	wrongDefault := replaceLineWithPrefix(t, original, "* `internet_charge_type` - ",
		"* `internet_charge_type` - (Optional, ForceNew, String) Billing method. "+
			"Defaults to `FooBar`. Valid values: `PayBy95`, `PayByBandwidth`, `PayByTraffic`, `PayByDominantTraffic`, `PayByOld95`.")
	writeTree(t, repo, map[string]string{pageRel: wrongDefault})
	c5 := commitAll(t, repo, "wrong documented default")
	patch = diffBetween(t, repo, c4, c5, "semantic.patch")

	res = runCLI(t, consistency, repo, "--diff", patch, "--semantic", "--json")
	if res.code != 0 {
		t.Fatalf("semantic exit = %d, want 0 (report-only); stdout %s stderr %s", res.code, res.stdout, res.stderr)
	}
	rep = parseConsistencyReport(t, res)
	if rep.Summary.Errors != 0 || rep.Summary.Failed != 0 || rep.Summary.Semantic == 0 {
		t.Fatalf("semantic summary = %+v, want report-only semantic warnings", rep.Summary)
	}
	semantic := resultsForRule(rep.Results, "doc/consistency-semantic")
	if len(semantic) != rep.Summary.Semantic {
		t.Errorf("semantic findings = %d, summary.semantic = %d", len(semantic), rep.Summary.Semantic)
	}
	for _, f := range semantic {
		if f.Severity != "warning" {
			t.Errorf("semantic finding %+v, want warning severity", f)
		}
	}
	if !hasMessage(semantic, `'internet_charge_type' default value mismatch: schema "PayByTraffic", docs "FooBar"`) {
		t.Errorf("semantic findings = %+v, want the default mismatch", semantic)
	}

	// Without --semantic the same change keeps the legacy-only output.
	legacyOnly := runCLI(t, consistency, repo, "--diff", patch, "--json")
	if legacyOnly.code != 0 {
		t.Fatalf("legacy exit = %d, want 0; stderr %s", legacyOnly.code, legacyOnly.stderr)
	}
	repLegacy := parseConsistencyReport(t, legacyOnly)
	if repLegacy.Summary.Semantic != 0 || len(resultsForRule(repLegacy.Results, "doc/consistency-semantic")) != 0 {
		t.Errorf("legacy report must not carry semantic findings: %+v", repLegacy)
	}

	// deleting the docs page while the entity stays registered fails.
	gitTrim(t, repo, "rm", "-q", pageRel)
	c6 := commitAll(t, repo, "delete docs page")
	patch = diffBetween(t, repo, c5, c6, "deleted-page.patch")
	res = runCLI(t, consistency, repo, "--diff", patch, "--json")
	if res.code != 1 {
		t.Fatalf("deleted-page exit = %d, want 1; stdout %s stderr %s", res.code, res.stdout, res.stderr)
	}
	rep = parseConsistencyReport(t, res)
	if !hasMessage(rep.Results, "is deleted but alicloud_common_bandwidth_package is still registered") {
		t.Errorf("deleted-page results = %+v, want the orphaned registration error", rep.Results)
	}
}

// TestScenarioRepoAcceptance exercises both gates on the live repository,
// the way the standalone full-corpus audits and the CI diff runs invoke them.
// Skipped under -short because the consistency binary links the whole
// provider and the full runs walk every documentation page.
func TestScenarioRepoAcceptance(t *testing.T) {
	if testing.Short() {
		t.Skip("live-repository acceptance scenarios skipped in -short mode")
	}
	doccheck, consistency := cliBinaries(t)
	root := repoRoot(t)

	t.Run("model golden baseline is clean", func(t *testing.T) {
		// The stored corpus baseline is a point-in-time snapshot: any docs PR
		// legitimately changes the live tree, so comparing it belongs to the
		// opt-in acceptance run rather than every unit test invocation.
		if os.Getenv("DOCCHECK_ACCEPTANCE") != "1" {
			t.Skip("corpus golden baseline is point-in-time; set DOCCHECK_ACCEPTANCE=1 to verify the live tree")
		}
		res := runCLI(t, doccheck, root, "model", "--all", "--baseline", "scripts/doccheck/testdata/corpus.golden")
		if res.code != 0 {
			t.Fatalf("exit = %d, want 0; stdout %s stderr %s", res.code, res.stdout, res.stderr)
		}
		if !strings.Contains(res.stdout, "baseline ok:") {
			t.Errorf("stdout = %q, want baseline ok", res.stdout)
		}
	})

	t.Run("docs all mode reports the full corpus inventory", func(t *testing.T) {
		res := runCLI(t, doccheck, root, "docs", "--all", "--json")
		if res.code != 1 {
			t.Fatalf("exit = %d, want 1 (stock doc-value errors exist); stderr %s", res.code, res.stderr)
		}
		rep := parseDocsReport(t, res)
		if rep.Mode != "all" || rep.Summary.Rules != 5 || rep.Summary.FilesFailed != 0 ||
			rep.Summary.FilesSkipped != 0 || rep.Summary.FilesInScope < 2000 ||
			rep.Summary.FilesDiscovered != rep.Summary.FilesInScope ||
			rep.Summary.FilesChecked != rep.Summary.FilesInScope {
			t.Fatalf("summary = %+v, want a complete corpus audit", rep.Summary)
		}
		errCount := 0
		for _, f := range rep.Results {
			if f.Severity == "error" {
				errCount++
			}
		}
		if rep.Summary.Errors == 0 || rep.Summary.Errors != errCount {
			t.Fatalf("summary.errors = %d, error results = %d, want non-zero and equal", rep.Summary.Errors, errCount)
		}
	})

	t.Run("consistency all mode stays green in legacy mode", func(t *testing.T) {
		res := runCLI(t, consistency, root, "--all", "--json")
		if res.code != 0 {
			t.Fatalf("exit = %d, want 0; stdout %s stderr %s", res.code, res.stdout, res.stderr)
		}
		rep := parseConsistencyReport(t, res)
		if rep.Summary.Entities < 2000 || rep.Summary.Compared < 2000 ||
			rep.Summary.Compared != rep.Summary.Passed || rep.Summary.Failed != 0 ||
			rep.Summary.Errors != 0 || len(rep.Summary.FailedNames) != 0 {
			t.Fatalf("summary = %+v, want every entity compared and passed", rep.Summary)
		}
	})

	t.Run("consistency semantic stage is report-only", func(t *testing.T) {
		res := runCLI(t, consistency, root, "--all", "--semantic", "--json")
		if res.code != 0 {
			t.Fatalf("exit = %d, want 0 (warnings must not block); stdout %s stderr %s", res.code, res.stdout, res.stderr)
		}
		rep := parseConsistencyReport(t, res)
		if rep.Summary.Errors != 0 || rep.Summary.Failed != 0 || rep.Summary.Semantic == 0 {
			t.Fatalf("summary = %+v, want report-only semantic findings", rep.Summary)
		}
		semantic := resultsForRule(rep.Results, "doc/consistency-semantic")
		if len(semantic) != rep.Summary.Semantic {
			t.Errorf("semantic findings = %d, summary.semantic = %d", len(semantic), rep.Summary.Semantic)
		}
		for _, f := range semantic {
			if f.Severity != "warning" {
				t.Errorf("semantic finding %+v, want warning severity", f)
			}
		}
	})

	t.Run("code-only diff compares the entity on the live tree", func(t *testing.T) {
		src := "alicloud/service/cbwp/resource_alicloud_common_bandwidth_package.go"
		patch := filepath.Join(t.TempDir(), "code-only.patch")
		content := "diff --git a/" + src + " b/" + src + "\n" +
			"--- a/" + src + "\n" +
			"+++ b/" + src + "\n" +
			"@@ -1 +1 @@\n" +
			"-// old\n" +
			"+// new\n"
		if err := os.WriteFile(patch, []byte(content), 0o644); err != nil {
			t.Fatalf("write patch: %v", err)
		}
		res := runCLI(t, consistency, root, "--diff", patch, "--json")
		if res.code != 0 {
			t.Fatalf("exit = %d, want 0; stdout %s stderr %s", res.code, res.stdout, res.stderr)
		}
		rep := parseConsistencyReport(t, res)
		if rep.Summary.Entities != 1 || rep.Summary.Compared != 1 || rep.Summary.Passed != 1 || rep.Summary.Failed != 0 {
			t.Fatalf("summary = %+v, want the entity compared from the code path alone", rep.Summary)
		}
	})
}
