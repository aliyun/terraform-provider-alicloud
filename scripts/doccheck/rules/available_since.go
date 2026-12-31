package rules

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

// AvailableSince is the equivalent of the legacy --check-available-since gate
// in scripts/ci/run-document-checks.py: a newly added attribute bullet that
// claims "Available since vX.Y.Z" must name the next unreleased version, so
// the version may never be <= the latest released version. The check is
// inherently incremental - existing pages legitimately carry released
// versions - so it judges added lines in diff mode only and stays silent in
// all mode.
type AvailableSince struct {
	mu    sync.Mutex
	cache map[string]releasePair
}

func (*AvailableSince) ID() string           { return "doc/available-since" }
func (*AvailableSince) UsesAddedLines() bool { return true }

func (a *AvailableSince) Check(ctx *doccheck.Context) []doccheck.Result {
	if ctx.Mode != doccheck.ModeDiff || ctx.Doc == nil || ctx.Change == nil {
		return nil
	}
	versions := a.versions(ctx)
	if !versions.ok {
		return nil
	}
	doc := ctx.Doc
	removed := removedAttributeNames(ctx.Change)
	var results []doccheck.Result
	for _, line := range ctx.AddedLines() {
		match := availableSinceBulletRe.FindStringSubmatch(doc.Line(line))
		if match == nil {
			continue
		}
		attr, desc := match[1], match[2]
		// Rewording, reformatting or moving an existing attribute bullet
		// repeats the same attribute on a removed line; historical version
		// markers stay editable.
		if removed[attr] {
			continue
		}
		for _, since := range availableSinceRe.FindAllStringSubmatch(desc, -1) {
			ver, ok := parseSemver(since[1])
			if !ok || ver.greaterThan(versions.released) {
				continue
			}
			results = append(results, doccheck.Result{
				Line:     line,
				Severity: doccheck.SeverityError,
				Message: fmt.Sprintf(
					"newly added attribute `%s` declares `Available since v%s`, which is <= latest released version %s; use the next unreleased version %s",
					attr, since[1], versions.released, versions.suggestedNext),
			})
		}
	}
	return results
}

// versions returns the release metadata for the page's repository and base
// revision, reading it once per run instead of once per page.
func (a *AvailableSince) versions(ctx *doccheck.Context) releasePair {
	key := ctx.RepoDir + "\x00" + ctx.Base
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cache == nil {
		a.cache = map[string]releasePair{}
	}
	if pair, ok := a.cache[key]; ok {
		return pair
	}
	pair := loadReleaseVersions(ctx)
	a.cache[key] = pair
	return pair
}

// removedAttributeNames collects the attribute names that appear on removed
// attribute bullets of one file diff.
func removedAttributeNames(change *doccheck.FileChange) map[string]bool {
	if change == nil || len(change.RemovedTexts) == 0 {
		return nil
	}
	names := map[string]bool{}
	for _, text := range change.RemovedTexts {
		if match := availableSinceBulletRe.FindStringSubmatch(text); match != nil {
			names[match[1]] = true
		}
	}
	return names
}

// releasePair is the latest released version and the next version a new
// attribute must claim. ok is false when the release line cannot be
// determined, in which case the check is skipped.
type releasePair struct {
	released      semver
	suggestedNext semver
	ok            bool
}

const (
	changelogV2File     = "CHANGELOG-v2.md"
	changelogV1File     = "CHANGELOG.md"
	providerVersionFile = "alicloud/client/config/version.go"
)

var (
	changelogHeadingRe = regexp.MustCompile(`^##\s+v?(\d+\.\d+\.\d+)\s*\(([^)]+)\)\s*$`)
	providerVersionRe  = regexp.MustCompile(`\bproviderVersion\s*=\s*"v?(\d+\.\d+\.\d+)"`)
	stableTagRe        = regexp.MustCompile(`^v(\d+\.\d+\.\d+)$`)
	// availableSinceBulletRe matches an attribute bullet and captures its name
	// and description. Unlike the doc-value rule it accepts any leading
	// indentation and both bullet markers, mirroring the legacy gate.
	availableSinceBulletRe = regexp.MustCompile("^\\s*[*-]\\s+`([^`]+)`\\s*-\\s*(.*)$")
	availableSinceRe       = regexp.MustCompile(`(?i)\bAvailable\s+since\s+v(\d+\.\d+\.\d+)\b`)
)

// loadReleaseVersions gathers the release metadata for one page context: the
// changelog, the providerVersion constant and the repository's stable tags.
// When a base revision is known the changelog and version.go are read at that
// revision, because a release PR bumps them in the same diff and must not
// raise the released version it is documenting. Without a base revision (a
// pre-generated diff file) the working tree is the head side and is read
// instead.
func loadReleaseVersions(ctx *doccheck.Context) releasePair {
	read := func(path string) string {
		if ctx.Base != "" {
			out, err := gitOutput(ctx.RepoDir, "show", ctx.Base+":"+path)
			if err != nil {
				return ""
			}
			return out
		}
		b, err := os.ReadFile(filepath.Join(ctx.RepoDir, filepath.FromSlash(path)))
		if err != nil {
			return ""
		}
		return string(b)
	}
	tagsOut, _ := gitOutput(ctx.RepoDir, "tag", "-l", "v[0-9]*.[0-9]*.[0-9]*")
	var tags []string
	if strings.TrimSpace(tagsOut) != "" {
		tags = strings.Split(strings.TrimRight(tagsOut, "\n"), "\n")
	}
	return detectReleaseVersions(read, tags, func(major int) []string {
		if ctx.Base == "" {
			return nil
		}
		// A shallow CI checkout may be missing tags. Use the public release repository.
		timeout, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(timeout, "git", "ls-remote", "--tags", "--refs",
			"https://github.com/aliyun/terraform-provider-alicloud.git", fmt.Sprintf("refs/tags/v%d.*", major))
		cmd.Dir = ctx.RepoDir
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		out, err := cmd.Output()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Cannot verify stable release tags, retaining the metadata version.")
			return nil
		}
		var remote []string
		for _, line := range strings.Split(string(out), "\n") {
			if _, tag, ok := strings.Cut(line, "\trefs/tags/"); ok && stableTagRe.MatchString(tag) {
				remote = append(remote, tag)
			}
		}
		return remote
	})
}

func gitOutput(repoDir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoDir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// The client and release notes can advance before the official tag. Only
// trust a remote history that includes the preceding dated release.
func detectReleaseVersions(read func(string) string, tags []string, remoteTags func(int) []string) releasePair {
	var released, unreleased, previous *semver
	for _, name := range []string{changelogV2File, changelogV1File} {
		for _, line := range strings.Split(read(name), "\n") {
			match := changelogHeadingRe.FindStringSubmatch(strings.TrimSpace(line))
			if match == nil {
				continue
			}
			ver, ok := parseSemver(match[1])
			if !ok {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(match[2]), "unreleased") {
				if unreleased == nil || ver.greaterThan(*unreleased) {
					v := ver
					unreleased = &v
				}
				continue
			}
			v := ver
			if released == nil {
				released = &v
				continue
			}
			previous = &v
			break
		}
		if released != nil || unreleased != nil {
			break
		}
	}
	if match := providerVersionRe.FindStringSubmatch(read(providerVersionFile)); match != nil {
		client, ok := parseSemver(match[1])
		if ok && (released == nil || client.greaterThan(*released)) {
			released = &client
		} else if ok && client == *released && previous != nil && client.greaterThan(*previous) {
			remote := remoteTags(client[0])
			for _, tag := range remote {
				if tag == previous.String() {
					if unreleased == nil {
						unreleased = released
					}
					released = previous
					tags = append(tags, remote...)
					break
				}
			}
		}
	}
	for _, tag := range tags {
		match := stableTagRe.FindStringSubmatch(strings.TrimSpace(tag))
		if match == nil {
			continue
		}
		if ver, ok := parseSemver(match[1]); ok && (released == nil || ver.greaterThan(*released)) {
			v := ver
			released = &v
		}
	}
	if released == nil {
		return releasePair{}
	}
	next := semver{released[0], released[1] + 1, 0}
	if unreleased != nil && unreleased.greaterThan(*released) {
		next = *unreleased
	}
	return releasePair{released: *released, suggestedNext: next, ok: true}
}

// semver is a strict major.minor.patch triple.
type semver [3]int

func parseSemver(raw string) (semver, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	var v semver
	for i, part := range parts {
		if part == "" {
			return semver{}, false
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return semver{}, false
			}
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return semver{}, false
		}
		v[i] = n
	}
	return v, true
}

func (v semver) greaterThan(other semver) bool {
	for i := range v {
		if v[i] != other[i] {
			return v[i] > other[i]
		}
	}
	return false
}

func (v semver) String() string {
	return fmt.Sprintf("v%d.%d.%d", v[0], v[1], v[2])
}
