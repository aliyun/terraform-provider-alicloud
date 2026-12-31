package docmodel

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// Anomaly names a structural defect of one documentation page. The corpus
// baseline records the count of each anomaly so a new defect shows up as
// drift even when the page count and fingerprints are unchanged in the
// header.
type Anomaly string

const (
	AnomalyMissingFrontmatter Anomaly = "missing-frontmatter"
	AnomalyMissingTitle       Anomaly = "missing-title"
	AnomalyNoSections         Anomaly = "no-sections"
	AnomalyUnclosedFence      Anomaly = "unclosed-fence"
)

// anomalyOrder fixes the reporting order of anomaly names.
var anomalyOrder = []Anomaly{
	AnomalyMissingFrontmatter,
	AnomalyMissingTitle,
	AnomalyNoSections,
	AnomalyUnclosedFence,
}

// Anomalies returns the structural anomalies of d in anomalyOrder.
func Anomalies(d *Doc) []Anomaly {
	if d == nil {
		return nil
	}
	var out []Anomaly
	if d.Frontmatter == nil {
		out = append(out, AnomalyMissingFrontmatter)
	}
	if d.Title == "" {
		out = append(out, AnomalyMissingTitle)
	}
	if len(d.Headings) == 0 {
		out = append(out, AnomalyNoSections)
	}
	for _, f := range d.Fences {
		if !fenceClosed(d, f) {
			out = append(out, AnomalyUnclosedFence)
			break
		}
	}
	return out
}

// fenceClosed reports whether the fence ending at f.EndLine has a matching
// closing line. Indented blocks are always closed by the AST; fences the raw
// scan did not open are attributed to the AST walk and left alone.
func fenceClosed(d *Doc, f Fence) bool {
	if f.Indented {
		return true
	}
	m := fenceOpenRe.FindStringSubmatch(stripBlockquotePrefix(d.Line(f.Line)))
	if m == nil {
		return true
	}
	return isFenceClose(stripBlockquotePrefix(d.Line(f.EndLine)), m[1][0], len(m[1]))
}

// baselineHeader is the first line of a stored baseline file. Comment lines
// ("# key: value") carry the metadata; the remaining lines are
// "<fingerprint>  <path>" entries sorted by path.
const baselineHeader = "# doccheck model baseline v1"

// BaselineEntry is one page fingerprint of the full corpus.
type BaselineEntry struct {
	Fingerprint string
	Path        string
}

// Baseline is a parsed golden baseline file.
type Baseline struct {
	Root      string
	Commit    string
	Files     int
	Digest    string
	Anomalies map[Anomaly]int
	Entries   []BaselineEntry
}

// DigestEntries returns the sha256 digest over the "<fingerprint>  <path>"
// lines in the given order; callers keep entries sorted by path.
func DigestEntries(entries []BaselineEntry) string {
	var b strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&b, "%s  %s\n", e.Fingerprint, e.Path)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// FormatBaseline renders the baseline text for a full-corpus scan. The
// digest covers only the fingerprint lines, so comment metadata can change
// without invalidating it.
func FormatBaseline(root, commit string, entries []BaselineEntry, anomalies map[Anomaly]int) string {
	var b strings.Builder
	b.WriteString(baselineHeader + "\n")
	if root != "" {
		fmt.Fprintf(&b, "# root: %s\n", root)
	}
	if commit != "" {
		fmt.Fprintf(&b, "# commit: %s\n", commit)
	}
	fmt.Fprintf(&b, "# files: %d\n", len(entries))
	fmt.Fprintf(&b, "# digest: %s\n", DigestEntries(entries))
	for _, a := range anomalyOrder {
		fmt.Fprintf(&b, "# anomaly: %s %d\n", a, anomalies[a])
	}
	for _, e := range entries {
		fmt.Fprintf(&b, "%s  %s\n", e.Fingerprint, e.Path)
	}
	return b.String()
}

// ParseBaseline parses a baseline file produced by FormatBaseline.
func ParseBaseline(text string) (*Baseline, error) {
	b := &Baseline{
		Files:     -1,
		Anomalies: map[Anomaly]int{},
	}
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			body := strings.TrimSpace(strings.TrimPrefix(line, "#"))
			key, value, ok := strings.Cut(body, ":")
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			switch strings.TrimSpace(key) {
			case "root":
				b.Root = value
			case "commit":
				b.Commit = value
			case "files":
				n, err := strconv.Atoi(value)
				if err != nil {
					return nil, fmt.Errorf("baseline line %d: invalid files count %q", i+1, value)
				}
				b.Files = n
			case "digest":
				b.Digest = value
			case "anomaly":
				fields := strings.Fields(value)
				if len(fields) != 2 {
					return nil, fmt.Errorf("baseline line %d: invalid anomaly %q", i+1, value)
				}
				n, err := strconv.Atoi(fields[1])
				if err != nil {
					return nil, fmt.Errorf("baseline line %d: invalid anomaly count %q", i+1, value)
				}
				b.Anomalies[Anomaly(fields[0])] = n
			}
			continue
		}
		fp, path, ok := strings.Cut(line, "  ")
		if !ok || fp == "" || path == "" {
			return nil, fmt.Errorf("baseline line %d: malformed entry %q", i+1, line)
		}
		b.Entries = append(b.Entries, BaselineEntry{Fingerprint: fp, Path: path})
	}
	return b, nil
}

// BaselineChange is a page whose fingerprint differs from the baseline.
type BaselineChange struct {
	Path     string
	Baseline string
	Current  string
}

// AnomalyCount is one anomaly count recorded today against the baseline.
type AnomalyCount struct {
	Anomaly  Anomaly
	Baseline int
	Current  int
}

// BaselineDiff is the drift between a stored baseline and the current
// full-corpus scan.
type BaselineDiff struct {
	Added      []BaselineEntry
	Removed    []BaselineEntry
	Changed    []BaselineChange
	Anomalies  []AnomalyCount
	DigestBase string
	DigestNow  string
	FilesBase  int
	FilesNow   int
}

// Empty reports whether the current corpus matches the baseline exactly.
func (d *BaselineDiff) Empty() bool {
	return len(d.Added) == 0 && len(d.Removed) == 0 && len(d.Changed) == 0 && len(d.Anomalies) == 0
}

// Report renders the drift as human readable text.
func (d *BaselineDiff) Report() string {
	if d.Empty() {
		return fmt.Sprintf("baseline ok: %d files, digest %s\n", d.FilesNow, d.DigestNow)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "baseline drift: %d added, %d removed, %d changed, %d anomaly changes\n",
		len(d.Added), len(d.Removed), len(d.Changed), len(d.Anomalies))
	for _, e := range d.Added {
		fmt.Fprintf(&b, "  added    %s\n", e.Path)
	}
	for _, e := range d.Removed {
		fmt.Fprintf(&b, "  removed  %s\n", e.Path)
	}
	for _, c := range d.Changed {
		fmt.Fprintf(&b, "  changed  %s\n", c.Path)
	}
	for _, a := range d.Anomalies {
		fmt.Fprintf(&b, "  anomaly  %s: %d -> %d\n", a.Anomaly, a.Baseline, a.Current)
	}
	return b.String()
}

// CompareBaseline diffs entries and anomaly counts against base. Entries
// present in base alone are reported as removed, entries only in the current
// scan as added, and shared paths with a different fingerprint as changed.
func CompareBaseline(base *Baseline, entries []BaselineEntry, anomalies map[Anomaly]int) *BaselineDiff {
	diff := &BaselineDiff{
		DigestBase: base.Digest,
		DigestNow:  DigestEntries(entries),
		FilesBase:  len(base.Entries),
		FilesNow:   len(entries),
	}
	baseByPath := make(map[string]string, len(base.Entries))
	for _, e := range base.Entries {
		baseByPath[e.Path] = e.Fingerprint
	}
	curByPath := make(map[string]string, len(entries))
	for _, e := range entries {
		curByPath[e.Path] = e.Fingerprint
		old, ok := baseByPath[e.Path]
		if !ok {
			diff.Added = append(diff.Added, e)
			continue
		}
		if old != e.Fingerprint {
			diff.Changed = append(diff.Changed, BaselineChange{Path: e.Path, Baseline: old, Current: e.Fingerprint})
		}
	}
	for _, e := range base.Entries {
		if _, ok := curByPath[e.Path]; !ok {
			diff.Removed = append(diff.Removed, e)
		}
	}
	for _, a := range anomalyOrder {
		old, now := base.Anomalies[a], anomalies[a]
		if old != now {
			diff.Anomalies = append(diff.Anomalies, AnomalyCount{Anomaly: a, Baseline: old, Current: now})
		}
	}
	return diff
}
