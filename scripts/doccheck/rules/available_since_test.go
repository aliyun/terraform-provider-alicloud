package rules

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

const availableSinceChangelog = "## 2.5.0 (Unreleased)\n\n## 2.4.0 (November 27, 2026)\n"

// availableSinceRun runs the rule on one page against a repository fixture
// whose changelog declares v2.4.0 released and v2.5.0 unreleased.
func availableSinceRun(t *testing.T, lines []string, added []int, removed []string) []doccheck.Result {
	t.Helper()
	root := writeFixtureFiles(t, map[string]string{
		changelogV2File: availableSinceChangelog,
	})
	doc := parseRuleDoc(t, "website/docs/r/demo.html.markdown", lines)
	return (&AvailableSince{}).Check(&doccheck.Context{
		Doc: doc,
		Change: &doccheck.FileChange{
			Path:         doc.Path,
			AddedLines:   added,
			RemovedTexts: removed,
		},
		Mode:    doccheck.ModeDiff,
		RepoDir: root,
	})
}

// runGit executes one git command in dir, failing the test on error.
func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// initGitRepo creates a repository whose commits need no user or hook setup
// from the host.
func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "init", "-q", "-b", "master")
	runGit(t, dir, "config", "core.hooksPath", "/dev/null")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@example.invalid")
}

func TestAvailableSinceDetectReleaseVersions(t *testing.T) {
	cases := []struct {
		name     string
		files    map[string]string
		tags     []string
		wantOK   bool
		released string
		next     string
	}{
		{
			name: "changelog v2 preferred over v1",
			files: map[string]string{
				changelogV2File: "## 2.5.0 (Unreleased)\n\n## 2.4.0 (November 27, 2026)\n",
				changelogV1File: "## 1.295.0 (Unreleased)\n\n## 1.294.0 (October 8, 2026)\n",
			},
			wantOK:   true,
			released: "v2.4.0",
			next:     "v2.5.0",
		},
		{
			name: "fallback to changelog v1 when v2 is absent",
			files: map[string]string{
				changelogV1File: "## 1.295.0 (Unreleased)\n\n## 1.294.0 (October 8, 2026)\n",
			},
			wantOK:   true,
			released: "v1.294.0",
			next:     "v1.295.0",
		},
		{
			name: "providerVersion raises the released version",
			files: map[string]string{
				changelogV2File:     "## 2.4.0 (November 27, 2026)\n",
				providerVersionFile: "package config\n\nconst providerVersion = \"2.6.0\"\n",
			},
			wantOK:   true,
			released: "v2.6.0",
			next:     "v2.7.0",
		},
		{
			name: "stable tags beat changelog and prereleases are ignored",
			files: map[string]string{
				changelogV2File: "## 2.4.0 (November 27, 2026)\n",
			},
			tags:     []string{"v2.6.0-beta1", "v2.7.0", "bench-holdout-cr-999", "v2.5.1"},
			wantOK:   true,
			released: "v2.7.0",
			next:     "v2.8.0",
		},
		{
			name:  "nothing determines the release line",
			files: map[string]string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			read := func(path string) string { return tc.files[path] }
			pair := detectReleaseVersions(read, tc.tags, func(int) []string { return nil })
			if pair.ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (pair %+v)", pair.ok, tc.wantOK, pair)
			}
			if !tc.wantOK {
				return
			}
			if pair.released.String() != tc.released || pair.suggestedNext.String() != tc.next {
				t.Fatalf("released/next = %s/%s, want %s/%s", pair.released, pair.suggestedNext, tc.released, tc.next)
			}
		})
	}
}

func TestAvailableSinceReadsBaseRevisionAndTags(t *testing.T) {
	root := writeFixtureFiles(t, map[string]string{"README.md": "# Demo\n"})
	initGitRepo(t, root)
	runGit(t, root, "add", "README.md")
	runGit(t, root, "commit", "-q", "-m", "init")
	runGit(t, root, "tag", "v2.4.0")
	runGit(t, root, "tag", "v2.6.0-beta1")
	runGit(t, root, "tag", "bench-holdout-cr-999")

	// The changelog exists only in the working tree: invisible at the base
	// revision, visible in the working tree fallback.
	src, err := os.ReadFile(filepath.Join(root, changelogV2File))
	if err == nil {
		t.Fatalf("fixture must not contain %s: %s", changelogV2File, src)
	}
	if err := os.WriteFile(filepath.Join(root, changelogV2File), []byte("## 2.5.0 (December 4, 2026)\n"), 0o644); err != nil {
		t.Fatalf("write changelog: %v", err)
	}

	pair := loadReleaseVersions(&doccheck.Context{RepoDir: root, Base: "HEAD"})
	if !pair.ok || pair.released.String() != "v2.4.0" || pair.suggestedNext.String() != "v2.5.0" {
		t.Fatalf("base pair = %+v, want v2.4.0/v2.5.0", pair)
	}
	pair = loadReleaseVersions(&doccheck.Context{RepoDir: root})
	if !pair.ok || pair.released.String() != "v2.5.0" || pair.suggestedNext.String() != "v2.6.0" {
		t.Fatalf("worktree pair = %+v, want v2.5.0/v2.6.0", pair)
	}
}

func TestAvailableSinceNextUnreleasedVersionPasses(t *testing.T) {
	lines := []string{
		"# alicloud_demo",
		"",
		"* `new_star` - (Optional, Available since v2.5.0) Star bullet.",
		"- `new_dash` - (Computed, Available since v2.5.0) Dash bullet.",
	}
	if got := availableSinceRun(t, lines, []int{3, 4}, nil); len(got) != 0 {
		t.Fatalf("next version must pass, got %+v", got)
	}
}

func TestAvailableSinceReleasedOrOlderVersionFails(t *testing.T) {
	lines := []string{
		"# alicloud_demo",
		"* `stale_current` - (Optional, Available since v2.4.0) Same as latest tag.",
		"- `stale_older` - (Computed,Available since v2.3.0) Older than latest tag.",
	}
	got := availableSinceRun(t, lines, []int{2, 3}, nil)
	if len(got) != 2 {
		t.Fatalf("want 2 findings, got %+v", got)
	}
	want := "newly added attribute `stale_current` declares `Available since v2.4.0`, which is <= latest released version v2.4.0; use the next unreleased version v2.5.0"
	if got[0].Line != 2 || got[0].Severity != doccheck.SeverityError || got[0].Message != want {
		t.Errorf("first finding = %+v, want line 2: %s", got[0], want)
	}
	if got[1].Line != 3 || !strings.Contains(got[1].Message, "`stale_older`") ||
		!strings.Contains(got[1].Message, "v2.3.0") || !strings.Contains(got[1].Message, "v2.5.0") {
		t.Errorf("second finding = %+v", got[1])
	}
}

func TestAvailableSinceExistingBulletEditsAreExempt(t *testing.T) {
	lines := []string{
		"# alicloud_demo",
		"* `existing_attr` - (Optional, Available since v1.200.0) Better wording with `foo`.",
		"* `moved_attr` - (Optional, Available since v2.3.0) Relocated field.",
		"-> **NOTE:** Historical note: Available since v1.120.0 in legacy mode.",
	}
	removed := []string{
		"* `existing_attr` - (Optional, Available since v1.200.0) Old wording.",
		"* `moved_attr` - (Optional, Available since v2.3.0) Relocated field.",
	}
	if got := availableSinceRun(t, lines, []int{2, 3, 4}, removed); len(got) != 0 {
		t.Fatalf("edited or moved existing bullets must pass, got %+v", got)
	}
	// Without the removed bullets the same version claim is a new one.
	got := availableSinceRun(t, lines, []int{3}, nil)
	if len(got) != 1 || !strings.Contains(got[0].Message, "`moved_attr`") {
		t.Fatalf("want moved_attr finding, got %+v", got)
	}
}

func TestAvailableSinceRemovedBulletFromParsedDiff(t *testing.T) {
	diff := "--- a/website/docs/r/demo.html.markdown\n" +
		"+++ b/website/docs/r/demo.html.markdown\n" +
		"@@ -10,1 +10,1 @@\n" +
		"-* `existing_attr` - (Optional, Available since v1.200.0) Old wording.\n" +
		"+* `existing_attr` - (Optional, Available since v1.200.0) Better wording with `foo`.\n"
	changes, err := doccheck.ParseUnifiedDiff([]byte(diff))
	if err != nil {
		t.Fatalf("ParseUnifiedDiff: %v", err)
	}
	if len(changes) != 1 {
		t.Fatalf("len(changes) = %d, want 1", len(changes))
	}
	lines := make([]string, 9)
	for i := range lines {
		lines[i] = "filler"
	}
	lines = append(lines, "* `existing_attr` - (Optional, Available since v1.200.0) Better wording with `foo`.")
	doc := parseRuleDoc(t, changes[0].Path, lines)
	root := writeFixtureFiles(t, map[string]string{changelogV2File: availableSinceChangelog})
	got := (&AvailableSince{}).Check(&doccheck.Context{
		Doc:     doc,
		Change:  &changes[0],
		Mode:    doccheck.ModeDiff,
		RepoDir: root,
	})
	if len(got) != 0 {
		t.Fatalf("parsed removed bullet must exempt the edit, got %+v", got)
	}
}

func TestAvailableSinceAllModeIsSilent(t *testing.T) {
	doc := parseRuleDoc(t, "website/docs/r/demo.html.markdown", []string{
		"* `stock` - (Optional, Available since v1.0.0) Historical attribute.",
	})
	got := (&AvailableSince{}).Check(&doccheck.Context{Doc: doc, Mode: doccheck.ModeAll, RepoDir: t.TempDir()})
	if len(got) != 0 {
		t.Fatalf("all mode must stay silent, got %+v", got)
	}
}

func TestAvailableSinceEndToEndEngineDiff(t *testing.T) {
	const page = "website/docs/r/demo.html.markdown"
	root := writeFixtureFiles(t, map[string]string{
		changelogV2File: availableSinceChangelog,
		page:            "# alicloud_demo\n\n* `legacy` - (Optional, Available since v1.180.0) Old description.\n",
	})
	initGitRepo(t, root)
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-q", "-m", "base")
	runGit(t, root, "tag", "v2.4.0")
	base := runGit(t, root, "rev-parse", "HEAD")

	good := "# alicloud_demo\n\n" +
		"* `legacy` - (Optional, Available since v1.180.0) Clarified description.\n" +
		"* `valid_new` - (Optional, Available since v2.5.0) New field.\n"
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(page)), []byte(good), 0o644); err != nil {
		t.Fatalf("write good doc: %v", err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-q", "-m", "good")
	goodHead := runGit(t, root, "rev-parse", "HEAD")

	bad := good + "- `wrong_old` - (Optional, Available since v2.4.0) Wrong version.\n"
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(page)), []byte(bad), 0o644); err != nil {
		t.Fatalf("write bad doc: %v", err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-q", "-m", "bad")
	badHead := runGit(t, root, "rev-parse", "HEAD")

	run := func(head string) *doccheck.Report {
		t.Helper()
		reg := doccheck.NewRegistry()
		if err := reg.Register(&AvailableSince{}); err != nil {
			t.Fatalf("register: %v", err)
		}
		rep, err := doccheck.Run(reg, doccheck.Options{
			Mode:    doccheck.ModeDiff,
			Root:    "website/docs",
			RepoDir: root,
			Base:    base,
			Head:    head,
		})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		return rep
	}

	if rep := run(goodHead); len(rep.Results) != 0 {
		t.Fatalf("good commit must pass, got %+v", rep.Results)
	}
	rep := run(badHead)
	if len(rep.Results) != 1 {
		t.Fatalf("bad commit: want 1 finding, got %+v", rep.Results)
	}
	res := rep.Results[0]
	if res.Rule != "doc/available-since" || res.Path != page || res.Line != 5 {
		t.Errorf("finding = %+v, want doc/available-since at %s:5", res, page)
	}
	if !strings.Contains(res.Message, "`wrong_old`") || !strings.Contains(res.Message, "v2.4.0") ||
		!strings.Contains(res.Message, "v2.5.0") || strings.Contains(res.Message, "`legacy`") {
		t.Errorf("message = %q", res.Message)
	}
}

func TestAvailableSinceDatedCandidate(t *testing.T) {
	files := map[string]string{
		changelogV2File:     "## 2.9.0 (December 30, 2026)\n## 2.8.0 (December 23, 2026)\n",
		providerVersionFile: `var providerVersion = "2.9.0"`,
	}
	for _, tc := range []struct {
		name          string
		local, remote []string
		want, next    string
	}{
		{"shallow candidate", nil, []string{"v2.8.0", "v2.9.0-beta1"}, "v2.8.0", "v2.9.0"},
		{"published", nil, []string{"v2.8.0", "v2.9.0"}, "v2.9.0", "v2.10.0"},
		{"local release", []string{"v2.9.0"}, []string{"v2.8.0"}, "v2.9.0", "v2.10.0"},
		{"missing previous", nil, []string{"v2.7.0"}, "v2.9.0", "v2.10.0"},
		{"lookup failed", nil, nil, "v2.9.0", "v2.10.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pair := detectReleaseVersions(func(name string) string { return files[name] }, tc.local, func(int) []string { return tc.remote })
			if !pair.ok || pair.released.String() != tc.want || pair.suggestedNext.String() != tc.next {
				t.Fatalf("unexpected release metadata: %+v", pair)
			}
		})
	}
}
